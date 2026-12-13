package impl_test

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	constants "grovehub/services/integration/internal/app/constants/domain"
	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	contracts "grovehub/services/integration/internal/app/providers/contracts"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	repository "grovehub/services/integration/internal/app/repository/connection"
	testrepo "grovehub/services/integration/internal/app/repository/connectiontest"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/test/strategies/impl"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

func TestTestOperationsRejectMissingDependencies(t *testing.T) {
	service := impl.New(nil, nil, nil, nil, nil, nil, nil, nil)
	if _, err := service.RunTest(context.Background(), "tenant", "connection", "inbound"); !errors.Is(err, providerhelpers.ErrProviderUnavailable) {
		t.Fatalf("RunTest error = %v, want provider unavailable", err)
	}
	if _, err := service.ListTests(context.Background(), "tenant", "connection"); !errors.Is(err, providerhelpers.ErrProviderUnavailable) {
		t.Fatalf("ListTests error = %v, want provider unavailable", err)
	}
}

type probeStore struct {
	repository.ConnectionRepository
	connection entity.Connection
	getErr     error
	saveErr    error
	saved      []entity.ConnectionTest
}

func (s *probeStore) Get(_ context.Context, tenant, id string) (entity.Connection, error) {
	if tenant != "123e4567-e89b-42d3-a456-426614174000" || id != "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa" {
		return entity.Connection{}, errors.New("incorrect scope")
	}
	return s.connection, s.getErr
}

func (s *probeStore) UpdateTestSummary(context.Context, string, string, time.Time) error { return nil }

type probeTestRepository struct{ store *probeStore }

func (r probeTestRepository) Create(_ context.Context, result entity.ConnectionTest) error {
	r.store.saved = append(r.store.saved, result)
	return r.store.saveErr
}
func (probeTestRepository) ListByConnection(context.Context, string, int) ([]entity.ConnectionTest, error) {
	return nil, nil
}

var _ testrepo.Repository = probeTestRepository{}

type probeEvents struct{}

func (probeEvents) Enqueue(context.Context, infrastructure.Event) error { return nil }
func (probeEvents) RecordActivity(context.Context, entity.Connection, string, time.Time) error {
	return nil
}

type probeTokens struct {
	calls int
	err   error
}

func (p *probeTokens) ValidProviderToken(_ context.Context, _, _ string) (maildto.OAuthToken, error) {
	p.calls++
	return maildto.OAuthToken{AccessToken: "token"}, p.err
}

type probeMapper struct {
	mapper.ConnectionMapper
}

func (probeMapper) TestToResponse(row entity.ConnectionTest) dto.ConnectionTest {
	return dto.ConnectionTest{ID: row.ID, Status: row.Status, Detail: row.Detail}
}

// Embedding the registry is intentional: a changed tenant generation must
// stop the flow before any provider method can be called.
type unreachableRegistry struct {
	contracts.ActionRegistry
}

func TestRunTestChainFailures(t *testing.T) {
	injected := errors.New("private upstream details")
	mailbox := "test@example.com"
	for _, tc := range []struct {
		name      string
		direction string
		status    string
		getErr    error
		tokenErr  error
		saveErr   error
		changed   bool
		wantErr   error
		wantCalls int
		wantSaves int
	}{
		{"repository failure", constants.DirectionInbound, constants.Active, injected, nil, nil, false, injected, 0, 0},
		{"inactive connection", constants.DirectionInbound, constants.Disconnected, nil, nil, nil, false, helpers.ErrConnectionInactive, 0, 0},
		{"invalid direction", "invalid", constants.Active, nil, nil, nil, false, helpers.ErrInvalidConnection, 0, 0},
		{"token failure recorded", constants.DirectionInbound, constants.Active, nil, injected, nil, false, nil, 1, 1},
		{"outbound token failure recorded", constants.DirectionOutbound, constants.Active, nil, injected, nil, false, nil, 1, 1},
		{"missing registry recorded", constants.DirectionInbound, constants.Active, nil, nil, nil, false, nil, 1, 1},
		{"save failure", constants.DirectionInbound, constants.Active, nil, injected, injected, false, injected, 1, 1},
		{"generation change", constants.DirectionInbound, constants.Active, nil, nil, nil, true, helpers.ErrConnectionInactive, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &probeStore{
				connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", OwnerGID: "223e4567-e89b-42d3-a456-426614174000", Provider: "provider", Status: tc.status, ExternalID: &mailbox},
				getErr:     tc.getErr, saveErr: tc.saveErr,
			}
			tokens := &probeTokens{err: tc.tokenErr}
			ctx := context.Background()
			var db *gorm.DB
			var mock sqlmock.Sqlmock
			if tc.wantSaves == 1 {
				raw, sqlMock, openErr := sqlmock.New()
				if openErr != nil {
					t.Fatal(openErr)
				}
				t.Cleanup(func() { raw.Close() })
				mock = sqlMock
				db, openErr = gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true, SkipDefaultTransaction: true})
				if openErr != nil {
					t.Fatal(openErr)
				}
				mock.ExpectBegin()
				if tc.saveErr != nil {
					mock.ExpectRollback()
				} else {
					mock.ExpectCommit()
				}
			}
			var actions contracts.ActionRegistry
			if tc.changed {
				var generation int64
				ctx, _ = scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Tenant, TenantID: "123e4567-e89b-42d3-a456-426614174000", ProjectID: "323e4567-e89b-42d3-a456-426614174000"}, Capability: "integration.connection.test", PrincipalType: scope.System, PrincipalID: "integration"})
				ctx = helpers.WithTenantState(ctx, func(context.Context, string) (session.TenantState, error) {
					generation++
					return session.TenantState{ProjectID: "323e4567-e89b-42d3-a456-426614174000", Generation: generation, Active: true}, nil
				})
				actions = unreachableRegistry{}
			} else {
				ctx, _ = scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Tenant, TenantID: "123e4567-e89b-42d3-a456-426614174000", ProjectID: "323e4567-e89b-42d3-a456-426614174000"}, Capability: "integration.connection.test", PrincipalType: scope.System, PrincipalID: "integration"})
				ctx = helpers.WithTenantState(ctx, func(context.Context, string) (session.TenantState, error) {
					return session.TenantState{ProjectID: "323e4567-e89b-42d3-a456-426614174000", Generation: 1, Active: true}, nil
				})
			}
			result, err := impl.New(coredatabase.NewUnitOfWork(db), probeEvents{}, store, probeTestRepository{store}, actions, tokens, probeMapper{}, validatorimpl.NewConnectionValidator()).RunTest(ctx, "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", tc.direction)
			if !errors.Is(err, tc.wantErr) || tokens.calls != tc.wantCalls || len(store.saved) != tc.wantSaves {
				t.Fatalf("unexpected outcome: err=%v token calls=%d saved=%d", err, tokens.calls, len(store.saved))
			}
			if tc.wantSaves == 1 {
				row := store.saved[0]
				if row.Status != constants.TestFailed || row.Detail != "Provider connection test failed; upstream details redacted" || row.ConnectionID != "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa" || row.ID == "" || row.CompletedAt.Before(row.StartedAt) {
					t.Fatalf("unexpected persisted test: %+v", row)
				}
				if tc.wantErr == nil && (result.ID != row.ID || result.Detail != row.Detail) {
					t.Fatalf("unexpected response: %+v", result)
				}
			}
		})
	}
}
