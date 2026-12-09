package impl_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"strings"
	"testing"
	"time"

	"grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/entity"
	contracts "grovehub/services/integration/internal/app/providers/mailprovider/contracts"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	repository "grovehub/services/integration/internal/app/repository/connection"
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

func (s *chainOAuthStore) Activate(_ context.Context, _, _, _ string, encrypted []byte) error {
	s.activated = encrypted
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
	store := &chainOAuthStore{connection: entity.Connection{ID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", TenantID: "123e4567-e89b-42d3-a456-426614174000", Provider: "provider", Status: domainconstants.PendingSetup}}
	provider := &chainOAuthProvider{token: maildto.OAuthToken{AccessToken: "access", RefreshToken: "refresh"}}
	service := impl.New(store, chainOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator())
	ctx := session.WithTenantCheck(context.Background(), func(_ context.Context, _ string) (int64, error) {
		return 7, nil
	})
	start, err := service.BeginOAuth(ctx, "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	raw := strings.TrimPrefix(start.AuthorizationURL, "https://example.test/?state=")
	hash := sha256.Sum256([]byte(raw))
	if len(raw) < 40 || store.state.Hash != hex.EncodeToString(hash[:]) || store.state.SessionGeneration != 7 || store.state.ConnectionID != "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa" || !store.state.ExpiresAt.After(time.Now()) {
		t.Fatalf("invalid persisted OAuth state")
	}
	finish, err := service.FinishOAuth(ctx, "provider", "code", raw)
	if err != nil || finish.Status != domainconstants.Active {
		t.Fatalf("unexpected completion: %v, %v", finish, err)
	}
	decoded, err := cipher.Open(store.activated)
	if err != nil || decoded.RefreshToken != provider.token.RefreshToken {
		t.Fatal("credential encryption round trip failed")
	}
	if _, err := service.FinishOAuth(ctx, "provider", "code", raw); !errors.Is(err, helpers.ErrOAuthInvalid) || provider.exchanges != 1 {
		t.Fatal("replayed state reached provider")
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
			result, err := impl.New(store, chainOAuthRegistry{provider: provider}, cipher, validatorimpl.NewConnectionValidator()).ValidProviderToken(context.Background(), "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "provider")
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
