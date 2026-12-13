package impl_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"strings"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	"grovehub/services/integration/internal/app/entity"
	contracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	repository "grovehub/services/integration/internal/app/repository/connection"
	statecontract "grovehub/services/integration/internal/app/repository/oauthstate"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies/impl"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

type chainOAuthStore struct {
	repository.ConnectionRepository
	connection entity.Connection
	state      entity.OAuthState
	consumeErr error
	credential []byte
	activated  []byte
	updated    []byte
}

type stateStore struct{ store *chainOAuthStore }

func (s stateStore) Create(_ context.Context, state entity.OAuthState) error {
	s.store.state = state
	return nil
}
func (s stateStore) Consume(_ context.Context, hash string, _ time.Time, _ *string) (entity.OAuthState, error) {
	if hash != s.store.state.Hash {
		return entity.OAuthState{}, statecontract.ErrNotFound
	}
	state := s.store.state
	s.store.state = entity.OAuthState{}
	return state, nil
}
func (stateStore) DeleteByConnection(context.Context, string) error { return nil }

type credentialStore struct{ store *chainOAuthStore }

func (s credentialStore) Create(_ context.Context, value entity.OAuthCredential) error {
	s.store.activated = value.Ciphertext
	return nil
}
func (s credentialStore) GetByConnection(context.Context, string) (entity.OAuthCredential, error) {
	return entity.OAuthCredential{Ciphertext: s.store.credential}, nil
}
func (s credentialStore) Update(_ context.Context, value entity.OAuthCredential) error {
	s.store.updated = value.Ciphertext
	return nil
}
func (credentialStore) DeleteByConnection(context.Context, string) error { return nil }

type events struct {
	execution   scope.Execution
	action      string
	transaction bool
}

func (events) Enqueue(context.Context, infrastructure.Event) error { return nil }
func (e *events) RecordActivity(ctx context.Context, _ entity.Connection, action string, _ time.Time) error {
	e.execution, _ = scope.From(ctx)
	e.action = action
	e.transaction = coredatabase.TransactionActive(ctx)
	return nil
}

func (s *chainOAuthStore) Get(_ context.Context, _, _ string) (entity.Connection, error) {
	return s.connection, nil
}

func (s *chainOAuthStore) GetByID(_ context.Context, _ string) (entity.Connection, error) {
	return s.connection, nil
}

func (s *chainOAuthStore) SaveOAuthState(_ context.Context, state entity.OAuthState) error {
	s.state = state
	return nil
}

func (s *chainOAuthStore) ConsumeOAuthState(_ context.Context, hash string, _ time.Time) (entity.OAuthState, error) {
	if s.consumeErr != nil {
		return entity.OAuthState{}, s.consumeErr
	}
	if hash != s.state.Hash {
		return entity.OAuthState{}, repository.ErrOAuthStateInvalid
	}
	result := s.state
	s.state = entity.OAuthState{}
	return result, nil
}

func (s *chainOAuthStore) Activate(_ context.Context, _, _, _ string) error {
	s.activated = nil
	return nil
}

func (s *chainOAuthStore) Credential(_ context.Context, _ string) ([]byte, error) {
	return s.credential, nil
}

func (s *chainOAuthStore) UpdateCredential(_ context.Context, _ string, encrypted []byte) error {
	s.updated = encrypted
	return nil
}

type chainOAuthProvider struct {
	contracts.OAuthStrategy
	token     maildto.OAuthToken
	exchanges int
	refreshes int
}

func (p *chainOAuthProvider) AuthorizationURL(raw string) string {
	return "https://example.test/?state=" + raw
}

func (p *chainOAuthProvider) Exchange(_ context.Context, _ string) (maildto.OAuthToken, error) {
	p.exchanges++
	return p.token, nil
}

func (p *chainOAuthProvider) Mailbox(_ context.Context, _ maildto.OAuthToken) (string, error) {
	return "test@example.com", nil
}

func (p *chainOAuthProvider) Refresh(_ context.Context, _ maildto.OAuthToken) (maildto.OAuthToken, error) {
	p.refreshes++
	return p.token, nil
}

type chainOAuthRegistry struct {
	contracts.OAuthRegistry
	provider *chainOAuthProvider
}

func (r chainOAuthRegistry) Find(_ string) (contracts.OAuthStrategy, error) {
	return r.provider, nil
}

func TestOAuthStateChain(t *testing.T) {
	cipher, err := helpers.NewTokenCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	store := &chainOAuthStore{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", OwnerGID: "223e4567-e89b-42d3-a456-426614174000", Provider: "provider", Status: domainconstants.PendingSetup}}
	provider := &chainOAuthProvider{token: maildto.OAuthToken{AccessToken: "access", RefreshToken: "refresh"}}
	sqlConn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlConn.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlConn}), &gorm.Config{DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	eventRecorder := &events{}
	service := impl.New(coredatabase.NewUnitOfWork(db), eventRecorder, store, stateStore{store}, credentialStore{store}, chainOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator())
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Tenant, TenantID: store.connection.TenantID, ProjectID: "323e4567-e89b-42d3-a456-426614174000"}, Capability: "integration.connection.oauth", PrincipalType: scope.System, PrincipalID: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	ctx = helpers.WithTenantState(ctx, func(context.Context, string) (session.TenantState, error) {
		return session.TenantState{ProjectID: "323e4567-e89b-42d3-a456-426614174000", Generation: 7, Active: true}, nil
	})
	start, err := service.BeginOAuth(ctx, "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	rawState := strings.TrimPrefix(start.AuthorizationURL, "https://example.test/?state=")
	hash := sha256.Sum256([]byte(rawState))
	if len(rawState) < 40 || store.state.Hash != hex.EncodeToString(hash[:]) || store.state.SessionGeneration != 7 || store.state.ConnectionID != "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa" || !store.state.ExpiresAt.After(time.Now()) {
		t.Fatalf("invalid persisted OAuth state")
	}
	callbackProject := "323e4567-e89b-42d3-a456-426614174000"
	callbackCtx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Project, ProjectID: callbackProject}, Capability: authorizationconstants.OAuthCallbackCapability, CallerProjectID: callbackProject, PrincipalType: scope.Workload, PrincipalID: "integration", WorkloadID: "integration"})
	if err != nil {
		t.Fatal(err)
	}
	callbackCtx = helpers.WithTenantState(callbackCtx, func(context.Context, string) (session.TenantState, error) {
		return session.TenantState{ProjectID: callbackProject, Generation: 7, Active: true}, nil
	})
	mock.ExpectBegin()
	mock.ExpectCommit()
	finish, err := service.FinishOAuth(callbackCtx, "provider", "code", rawState)
	if err != nil || finish.Status != domainconstants.Active {
		t.Fatalf("unexpected completion: %v, %v", finish, err)
	}
	if eventRecorder.action != eventconstants.ActivityActivated || !eventRecorder.transaction || eventRecorder.execution.Target != (scope.Target{Level: scope.Tenant, ProjectID: callbackProject, TenantID: store.connection.TenantID}) || eventRecorder.execution.Capability != authorizationconstants.OAuthCallbackCapability || eventRecorder.execution.PrincipalType != scope.Workload || eventRecorder.execution.PrincipalID != "integration" || eventRecorder.execution.WorkloadID != "integration" || eventRecorder.execution.CallerProjectID != callbackProject {
		t.Fatalf("OAuth activation audit did not receive the trusted tenant-narrowed execution: %+v action=%s", eventRecorder.execution, eventRecorder.action)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	decoded, err := cipher.Open(store.activated)
	if err != nil || decoded.RefreshToken != provider.token.RefreshToken {
		t.Fatal("credential encryption round trip failed")
	}
	if _, err := service.FinishOAuth(callbackCtx, "provider", "code", rawState); !errors.Is(err, helpers.ErrOAuthInvalid) || provider.exchanges != 1 {
		t.Fatal("replayed state reached provider")
	}
}

func TestBeginOAuthMissingRegistryFailsClosed(t *testing.T) {
	cipher, err := helpers.NewTokenCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	store := &chainOAuthStore{connection: entity.Connection{
		ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000",
		OwnerGID: "223e4567-e89b-42d3-a456-426614174000", Provider: "provider", Status: domainconstants.PendingSetup,
	}}
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, TenantID: store.connection.TenantID, ProjectID: "323e4567-e89b-42d3-a456-426614174000"},
		Capability: "integration.connection.oauth", PrincipalType: scope.System, PrincipalID: "integration",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx = helpers.WithTenantState(ctx, func(context.Context, string) (session.TenantState, error) {
		return session.TenantState{ProjectID: "323e4567-e89b-42d3-a456-426614174000", Generation: 7, Active: true}, nil
	})
	for name, registry := range map[string]contracts.OAuthRegistry{
		"missing registry": nil,
		"missing provider": chainOAuthRegistry{},
	} {
		t.Run(name, func(t *testing.T) {
			service := impl.New(nil, nil, store, stateStore{store}, credentialStore{store}, registry, cipher, validatorimpl.NewConnectionValidator())
			_, err := service.BeginOAuth(ctx, store.connection.TenantID, store.connection.ID)
			if !errors.Is(err, helpers.ErrOAuthUnavailable) {
				t.Fatalf("expected OAuth unavailable, got %v", err)
			}
		})
	}
}

func TestOAuthCredentialChain(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		t.Run(map[bool]string{false: "reuse", true: "refresh"}[refresh], func(t *testing.T) {
			cipher, err := helpers.NewTokenCipher(make([]byte, 32))
			if err != nil {
				t.Fatal(err)
			}
			token := maildto.OAuthToken{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Now().Add(time.Hour)}
			if refresh {
				token.Expiry = time.Now().Add(-time.Minute)
			}
			encrypted, err := cipher.Seal(token)
			if err != nil {
				t.Fatal(err)
			}
			store := &chainOAuthStore{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", Provider: "provider", Status: domainconstants.Active}, credential: encrypted}
			provider := &chainOAuthProvider{token: maildto.OAuthToken{AccessToken: "new", RefreshToken: "refresh"}}
			ctx := session.WithTenantCheck(context.Background(), func(context.Context, string) (int64, error) { return 7, nil })
			result, err := impl.New(nil, nil, store, stateStore{store}, credentialStore{store}, chainOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator()).ValidProviderToken(ctx, "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "provider")
			if err != nil {
				t.Fatal(err)
			}
			if !refresh {
				if result.AccessToken != "old" || provider.refreshes != 0 || len(store.updated) != 0 {
					t.Fatal("valid credential was not reused")
				}
				return
			}
			decoded, err := cipher.Open(store.updated)
			if err != nil || result.AccessToken != "new" || decoded.AccessToken != "new" || provider.refreshes != 1 {
				t.Fatal("refreshed credential was not persisted")
			}
		})
	}
}
