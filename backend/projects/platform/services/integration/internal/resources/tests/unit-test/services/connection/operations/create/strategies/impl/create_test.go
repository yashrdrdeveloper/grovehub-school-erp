package impl_test

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/database"
	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	providers "grovehub/services/integration/internal/app/adapters"
	"grovehub/services/integration/internal/app/adapters/contracts"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection/impl"
	repository "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/create/strategies/impl"
	validator "grovehub/services/integration/internal/app/validators/connection"
)

type fixture struct {
	calls   []string
	failure string
	err     error
	ctx     context.Context
	tenant  string
	input   dto.CreateConnection
	stored  entity.Connection
}

type eventStore struct{}

func (eventStore) Enqueue(context.Context, infrastructure.Event) error { return nil }
func (eventStore) RecordActivity(context.Context, entity.Connection, string, time.Time) error {
	return nil
}

func (f *fixture) step(name string) error {
	f.calls = append(f.calls, name)
	if name == f.failure {
		return f.err
	}
	return nil
}

type validation struct {
	validator.ConnectionValidator
	f *fixture
}

func (v validation) CreateRules() coreannotation.ValidationRules[validator.CreateInput] {
	return coreannotation.ValidationRules[validator.CreateInput]{Validate: func(input validator.CreateInput) error {
		v.f.tenant, v.f.input = input.TenantID, input.Request
		return v.f.step("validate")
	}}
}

type provider struct{}

func (provider) Descriptor() providerdto.Descriptor {
	return providerdto.Descriptor{ID: "canonical-provider"}
}

type registry struct {
	contracts.Registry
	f *fixture
}

func (r registry) Find(id string) (providers.Provider, error) {
	if id != r.f.input.Provider {
		return nil, errors.New("wrong provider")
	}
	if err := r.f.step("provider"); err != nil {
		return nil, err
	}
	return provider{}, nil
}

type store struct {
	repository.ConnectionRepository
	f *fixture
}

func (s store) Create(ctx context.Context, value entity.Connection) error {
	s.f.ctx, s.f.stored = ctx, value
	return s.f.step("persist")
}

func TestConnectionCreationChain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tenantID, ownerID, projectID := "123e4567-e89b-42d3-a456-426614174000", "223e4567-e89b-42d3-a456-426614174000", "323e4567-e89b-42d3-a456-426614174000"
	ctx, err := scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Tenant, TenantID: tenantID, ProjectID: projectID}, Capability: "integration.connection.create", PrincipalType: scope.System, PrincipalID: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	ctx = connectionhelpers.WithTenantState(ctx, func(context.Context, string) (session.TenantState, error) {
		return session.TenantState{ProjectID: projectID, Generation: 1, Active: true}, nil
	})
	input := dto.CreateConnection{Provider: "requested-provider", OwnerGID: ownerID}
	for _, tc := range []struct {
		failure string
		calls   []string
	}{
		{"validate", []string{"validate"}},
		{"provider", []string{"validate", "provider"}},
		{"persist", []string{"validate", "provider", "persist"}},
		{"", []string{"validate", "provider", "persist"}},
	} {
		t.Run(tc.failure, func(t *testing.T) {
			f := &fixture{failure: tc.failure, err: errors.New("injected failure")}
			var db *gorm.DB
			var mock sqlmock.Sqlmock
			if tc.failure == "persist" || tc.failure == "" {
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
				if tc.failure == "persist" {
					mock.ExpectRollback()
				} else {
					mock.ExpectCommit()
				}
			}
			operation := impl.New(coredatabase.NewUnitOfWork(db), eventStore{}, store{f: f}, registry{f: f}, validation{f: f}, mapper.NewConnectionMapper())
			out, err := operation.Execute(ctx, tenantID, input)
			if !reflect.DeepEqual(f.calls, tc.calls) || f.tenant != tenantID || f.input != input {
				t.Fatalf("unexpected execution: %+v", f)
			}
			if tc.failure != "" {
				if !errors.Is(err, f.err) || out.ID != "" {
					t.Fatalf("unexpected failure: %+v %v", out, err)
				}
				return
			}
			id, parseErr := uuid.Parse(out.ID)
			if err != nil || parseErr != nil || id.Version() != 7 || !database.TransactionActive(f.ctx) ||
				out.ID != f.stored.ID || out.TenantID != tenantID || out.OwnerGID != ownerID ||
				out.Provider != "canonical-provider" || out.Status != domainconstants.PendingSetup ||
				out.CreatedAt.IsZero() || !out.CreatedAt.Equal(out.UpdatedAt) {
				t.Fatalf("unexpected connection: %+v %v", out, err)
			}
		})
	}
}
