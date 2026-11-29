package impl_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/session"
	constants "grovehub/services/integration/internal/app/constants/connections"
	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	contracts "grovehub/services/integration/internal/app/providers/contracts"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	repository "grovehub/services/integration/internal/app/repository/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/test/strategies/impl"
)

type probeStore struct {
	repository.ConnectionRepository
	connection entity.Connection
	getErr     error
	saveErr    error
	saved      []entity.ConnectionTest
}

func (s *probeStore) Get(_ context.Context, tenant, id string) (entity.Connection, error) {
	if tenant != "tenant" || id != "connection" {
		return entity.Connection{}, errors.New("incorrect scope")
	}
	return s.connection, s.getErr
}

func (s *probeStore) SaveTest(_ context.Context, result entity.ConnectionTest) error {
	s.saved = append(s.saved, result)
	return s.saveErr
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
		{"repository failure", constants.DirectionInbound, entity.StatusActive, injected, nil, nil, false, injected, 0, 0},
		{"inactive connection", constants.DirectionInbound, entity.StatusDisconnected, nil, nil, nil, false, helpers.ErrConnectionInactive, 0, 0},
		{"invalid direction", "invalid", entity.StatusActive, nil, nil, nil, false, helpers.ErrInvalidConnection, 0, 0},
		{"token failure recorded", constants.DirectionInbound, entity.StatusActive, nil, injected, nil, false, nil, 1, 1},
		{"outbound token failure recorded", constants.DirectionOutbound, entity.StatusActive, nil, injected, nil, false, nil, 1, 1},
		{"missing registry recorded", constants.DirectionInbound, entity.StatusActive, nil, nil, nil, false, nil, 1, 1},
		{"save failure", constants.DirectionInbound, entity.StatusActive, nil, injected, injected, false, injected, 1, 1},
		{"generation change", constants.DirectionInbound, entity.StatusActive, nil, nil, nil, true, helpers.ErrConnectionInactive, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &probeStore{
				connection: entity.Connection{ID: "connection", TenantID: "tenant", Provider: "provider", Status: tc.status, ExternalID: &mailbox},
				getErr: tc.getErr, saveErr: tc.saveErr,
			}
			tokens := &probeTokens{err: tc.tokenErr}
			ctx := context.Background()
			var actions contracts.ActionRegistry
			if tc.changed {
				var generation int64
				ctx = session.WithTenantCheck(ctx, func(_ context.Context, _ string) (int64, error) {
					generation++
					return generation, nil
				})
				actions = unreachableRegistry{}
			}
			result, err := impl.New(store, actions, tokens, probeMapper{}).RunTest(ctx, "tenant", "connection", tc.direction)
			if !errors.Is(err, tc.wantErr) || tokens.calls != tc.wantCalls || len(store.saved) != tc.wantSaves {
				t.Fatalf("unexpected outcome: err=%v token calls=%d saved=%d", err, tokens.calls, len(store.saved))
			}
			if tc.wantSaves == 1 {
				row := store.saved[0]
				if row.Status != constants.TestFailed || row.Detail != "Provider connection test failed; upstream details redacted" || row.ConnectionID != "connection" || row.ID == "" || row.CompletedAt.Before(row.StartedAt) {
					t.Fatalf("unexpected persisted test: %+v", row)
				}
				if tc.wantErr == nil && (result.ID != row.ID || result.Detail != row.Detail) {
					t.Fatalf("unexpected response: %+v", result)
				}
			}
		})
	}
}
