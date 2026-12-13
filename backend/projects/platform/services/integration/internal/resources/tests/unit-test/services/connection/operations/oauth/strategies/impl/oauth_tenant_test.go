package impl_test

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/strategies/impl"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/entity"
	mailcontracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	statecontract "grovehub/services/integration/internal/app/repository/oauthstate"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

type tenantOAuthRepository struct {
	connectionrepo.ConnectionRepository
	state                    entity.OAuthState
	connection               entity.Connection
	activated                bool
	encrypted                []byte
	credentialReads, updates int
}

type tenantStateStore struct{ repo *tenantOAuthRepository }

func (s tenantStateStore) Create(_ context.Context, value entity.OAuthState) error {
	s.repo.state = value
	return nil
}
func (s tenantStateStore) Consume(_ context.Context, hash string, now time.Time, _ *string) (entity.OAuthState, error) {
	if s.repo.state.Hash != hash || !s.repo.state.ExpiresAt.After(now) {
		return entity.OAuthState{}, statecontract.ErrNotFound
	}
	value := s.repo.state
	s.repo.state = entity.OAuthState{}
	return value, nil
}
func (tenantStateStore) DeleteByConnection(context.Context, string) error { return nil }

type tenantCredentialStore struct{ repo *tenantOAuthRepository }

func (s tenantCredentialStore) Create(context.Context, entity.OAuthCredential) error {
	s.repo.activated = true
	return nil
}
func (s tenantCredentialStore) GetByConnection(context.Context, string) (entity.OAuthCredential, error) {
	s.repo.credentialReads++
	return entity.OAuthCredential{Ciphertext: s.repo.encrypted}, nil
}
func (s tenantCredentialStore) Update(_ context.Context, value entity.OAuthCredential) error {
	s.repo.updates++
	s.repo.encrypted = value.Ciphertext
	return nil
}
func (tenantCredentialStore) DeleteByConnection(context.Context, string) error { return nil }

func (r *tenantOAuthRepository) Get(_ context.Context, tenant, id string) (entity.Connection, error) {
	if tenant != r.connection.TenantID || id != r.connection.ID {
		return entity.Connection{}, connectionrepo.ErrConnectionNotFound
	}
	return r.connection, nil
}
func (r *tenantOAuthRepository) GetByID(_ context.Context, id string) (entity.Connection, error) {
	if id != r.connection.ID {
		return entity.Connection{}, connectionrepo.ErrConnectionNotFound
	}
	return r.connection, nil
}
func (r *tenantOAuthRepository) SaveOAuthState(_ context.Context, state entity.OAuthState) error {
	r.state = state
	return nil
}
func (r *tenantOAuthRepository) ConsumeOAuthState(_ context.Context, hash string, now time.Time) (entity.OAuthState, error) {
	if r.state.Hash != hash || !r.state.ExpiresAt.After(now) {
		return entity.OAuthState{}, connectionrepo.ErrOAuthStateInvalid
	}
	state := r.state
	r.state = entity.OAuthState{}
	return state, nil
}
func (r *tenantOAuthRepository) Activate(context.Context, string, string, string) error {
	r.activated = true
	return nil
}

type tenantOAuthProvider struct {
	mailcontracts.OAuthStrategy
	exchanges  int
	onExchange func()
	refreshes  int
	onRefresh  func()
}

func (p *tenantOAuthProvider) AuthorizationURL(state string) string { return state }
func (p *tenantOAuthProvider) Exchange(context.Context, string) (maildto.OAuthToken, error) {
	p.exchanges++
	if p.onExchange != nil {
		p.onExchange()
	}
	return maildto.OAuthToken{AccessToken: "test-access", RefreshToken: "test-refresh"}, nil
}
func (p *tenantOAuthProvider) Mailbox(context.Context, maildto.OAuthToken) (string, error) {
	return "mail@example.test", nil
}

type tenantOAuthRegistry struct {
	mailcontracts.OAuthRegistry
	provider *tenantOAuthProvider
}

func (r tenantOAuthRegistry) Find(string) (mailcontracts.OAuthStrategy, error) {
	return r.provider, nil
}

func TestTenantOAuthGeneration(t *testing.T) {
	for _, tc := range []struct {
		name                                                             string
		legacy, disabled, reactivated, changeDuringExchange, unavailable bool
		exchanges                                                        int
		activate                                                         bool
	}{
		{name: "active", exchanges: 1, activate: true},
		{name: "disabled", disabled: true},
		{name: "reactivated", reactivated: true},
		{name: "legacy", legacy: true},
		{name: "registry unavailable", unavailable: true},
		{name: "generation changes during provider exchange", changeDuringExchange: true, exchanges: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &tenantOAuthRepository{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", OwnerGID: "223e4567-e89b-42d3-a456-426614174000", Provider: "GMAIL", Status: domainconstants.PendingSetup}}
			provider := &tenantOAuthProvider{}
			cipher, err := helpers.NewTokenCipher(make([]byte, 32))
			if err != nil {
				t.Fatal(err)
			}
			var db *gorm.DB
			var mock sqlmock.Sqlmock
			if tc.activate {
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
				mock.ExpectCommit()
			}
			operation := impl.New(coredatabase.NewUnitOfWork(db), &events{}, repo, tenantStateStore{repo}, tenantCredentialStore{repo}, tenantOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator())
			generation := int64(1)
			active, available := true, true
			base, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Tenant, TenantID: "123e4567-e89b-42d3-a456-426614174000", ProjectID: "323e4567-e89b-42d3-a456-426614174000"}, Capability: "integration.connection.oauth", PrincipalType: scope.System, PrincipalID: "integration"})
			if err != nil {
				t.Fatal(err)
			}
			ctx := helpers.WithTenantState(base, func(_ context.Context, tenant string) (schoolgateway.TenantState, error) {
				if tenant != "123e4567-e89b-42d3-a456-426614174000" {
					t.Fatal("unexpected tenant", tenant)
				}
				if !active || !available {
					return schoolgateway.TenantState{}, schoolgateway.ErrTenantDenied
				}
				return schoolgateway.TenantState{ProjectID: "323e4567-e89b-42d3-a456-426614174000", Generation: generation, Active: true}, nil
			})
			beginCtx := ctx
			if tc.legacy {
				beginCtx = context.Background()
			}
			start, err := operation.BeginOAuth(beginCtx, "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa")
			if err != nil {
				t.Fatal(err)
			}
			want := int64(1)
			if tc.legacy {
				want = 0
			}
			if repo.state.SessionGeneration != want {
				t.Fatal("wrong saved generation", repo.state.SessionGeneration)
			}
			if tc.disabled {
				active = false
				generation++
			}
			if tc.reactivated {
				generation++
			}
			if tc.unavailable {
				available = false
			}
			if tc.changeDuringExchange {
				provider.onExchange = func() { generation++ }
			}
			callbackProject := "323e4567-e89b-42d3-a456-426614174000"
			callback, callbackErr := scope.WithVerifiedExecution(context.Background(), scope.Execution{Target: scope.Target{Level: scope.Project, ProjectID: callbackProject}, Capability: "integration.oauth.callback", CallerProjectID: callbackProject, PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
			if callbackErr != nil {
				t.Fatal(callbackErr)
			}
			callback = helpers.WithTenantState(callback, func(_ context.Context, _ string) (schoolgateway.TenantState, error) {
				return schoolgateway.TenantState{ProjectID: callbackProject, Generation: generation, Active: active && available}, nil
			})
			_, err = operation.FinishOAuth(callback, "GMAIL", "code", start.AuthorizationURL)
			if tc.activate && err != nil {
				t.Fatal(err)
			}
			if !tc.activate && !errors.Is(err, helpers.ErrOAuthInvalid) {
				t.Fatal("expected invalid state", err)
			}
			if provider.exchanges != tc.exchanges || repo.activated != tc.activate {
				t.Fatal("unexpected side effects", provider.exchanges, repo.activated)
			}
			if mock != nil {
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = operation.FinishOAuth(ctx, "GMAIL", "code", start.AuthorizationURL); !errors.Is(err, helpers.ErrOAuthInvalid) {
				t.Fatal("replayed state accepted", err)
			}
		})
	}
}

func TestTenantOAuthBeginDeniesStaleActor(t *testing.T) {
	repo := &tenantOAuthRepository{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", Provider: "GMAIL", Status: domainconstants.PendingSetup, OwnerGID: "person"}}
	cipher, err := helpers.NewTokenCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	operation := impl.New(nil, nil, repo, nil, nil, tenantOAuthRegistry{provider: &tenantOAuthProvider{}}, cipher, validatorimpl.NewConnectionValidator())
	ctx := schoolgateway.WithTenantCheck(context.Background(), func(context.Context, string) (int64, error) { return 2, nil })
	ctx = schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{AccountID: "account", PersonGID: "person", SessionID: "session", TenantID: "123e4567-e89b-42d3-a456-426614174000", SessionGeneration: 1})
	if _, err := operation.BeginOAuth(ctx, "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"); !errors.Is(err, helpers.ErrOAuthInvalid) {
		t.Fatal("stale actor accepted", err)
	}
	if repo.state.Hash != "" {
		t.Fatal("state issued for stale actor")
	}
}

func (r *tenantOAuthRepository) Credential(context.Context, string) ([]byte, error) {
	r.credentialReads++
	return r.encrypted, nil
}
func (r *tenantOAuthRepository) UpdateCredential(_ context.Context, _ string, encrypted []byte) error {
	r.updates++
	r.encrypted = encrypted
	return nil
}
func (p *tenantOAuthProvider) Refresh(context.Context, maildto.OAuthToken) (maildto.OAuthToken, error) {
	p.refreshes++
	if p.onRefresh != nil {
		p.onRefresh()
	}
	return maildto.OAuthToken{AccessToken: "refreshed", RefreshToken: "test-refresh", Expiry: time.Now().Add(time.Hour)}, nil
}

func TestProviderTokenTenantLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name                                                             string
		disabled, staleActor, wrongProvider, changeDuringRefresh, cached bool
		reads, refreshes, updates                                        int
		allow                                                            bool
	}{
		{name: "disabled", disabled: true},
		{name: "stale actor", staleActor: true},
		{name: "wrong provider", wrongProvider: true},
		{name: "cached active credential", cached: true, reads: 1, allow: true},
		{name: "active refresh", reads: 1, refreshes: 1, updates: 1, allow: true},
		{name: "disabled and reactivated during refresh", changeDuringRefresh: true, reads: 1, refreshes: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cipher, err := helpers.NewTokenCipher(make([]byte, 32))
			if err != nil {
				t.Fatal(err)
			}
			expiry := time.Now().Add(-time.Hour)
			if tc.cached {
				expiry = time.Now().Add(time.Hour)
			}
			encrypted, err := cipher.Seal(maildto.OAuthToken{AccessToken: "cached", RefreshToken: "test-refresh", Expiry: expiry})
			if err != nil {
				t.Fatal(err)
			}
			repo := &tenantOAuthRepository{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", Provider: "GMAIL", Status: domainconstants.Active}, encrypted: encrypted}
			generation := int64(2)
			provider := &tenantOAuthProvider{}
			if tc.changeDuringRefresh {
				provider.onRefresh = func() { generation++ }
			}
			operation := impl.New(nil, nil, repo, nil, tenantCredentialStore{repo}, tenantOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator())
			ctx := helpers.WithTenantState(context.Background(), func(_ context.Context, tenant string) (schoolgateway.TenantState, error) {
				if tenant != "123e4567-e89b-42d3-a456-426614174000" {
					t.Fatal("untrusted tenant", tenant)
				}
				return schoolgateway.TenantState{Generation: generation, Active: !tc.disabled}, nil
			})
			if tc.staleActor {
				ctx = schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{AccountID: "account", PersonGID: "person", SessionID: "session", TenantID: "123e4567-e89b-42d3-a456-426614174000", SessionGeneration: 1})
			}
			providerID := "GMAIL"
			if tc.wrongProvider {
				providerID = "OUTLOOK"
			}
			token, err := operation.ValidProviderToken(ctx, "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", providerID)
			if tc.allow {
				if err != nil || token.AccessToken == "" {
					t.Fatal("valid token denied", err)
				}
			} else if !errors.Is(err, helpers.ErrConnectionInactive) || token.AccessToken != "" {
				t.Fatal("credential exposed", err)
			}
			if repo.credentialReads != tc.reads || provider.refreshes != tc.refreshes || repo.updates != tc.updates {
				t.Fatal("unexpected side effects", repo.credentialReads, provider.refreshes, repo.updates)
			}
		})
	}
}
