package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	oauthcredential "grovehub/services/integration/internal/app/repository/oauthcredential"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/flows"
)

// @ChainOfResponsibility
func (s *oauthStrategy) ValidProviderToken(ctx context.Context, connectionID, provider string) (maildto.OAuthToken, error) {
	state := flows.Credential{ConnectionID: connectionID, Provider: provider}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadCredentialConnection, s.openCredential, s.reuseCredential, s.refreshCredential)
	return result, err
}

func (s *oauthStrategy) loadCredentialConnection(ctx context.Context, state *flows.Credential) corepipeline.Outcome[maildto.OAuthToken] {
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrOAuthUnavailable)
	}
	connection, err := s.repository.GetByID(ctx, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	if connection.Status != domainconstants.Active || connection.Provider != state.Provider {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrConnectionInactive)
	}
	if err := connectionhelpers.RequireConnectionOwner(ctx, connection.TenantID, false); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, connection.TenantID)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	state.Connection = connection
	state.Generation = generation
	return corepipeline.Next[maildto.OAuthToken]()
}

func (s *oauthStrategy) openCredential(ctx context.Context, state *flows.Credential) corepipeline.Outcome[maildto.OAuthToken] {
	if utils.IsNull(s.credentials) || utils.IsNull(s.cipher) {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrOAuthUnavailable)
	}
	credential, err := s.credentials.GetByConnection(ctx, state.ConnectionID)
	if errors.Is(err, oauthcredential.ErrNotFound) {
		err = connectionrepo.ErrConnectionNotFound
	}
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	token, err := s.cipher.Open(credential.Ciphertext)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	state.Token = token
	return corepipeline.Next[maildto.OAuthToken]()
}

func (s *oauthStrategy) reuseCredential(ctx context.Context, state *flows.Credential) corepipeline.Outcome[maildto.OAuthToken] {
	if time.Until(state.Token.Expiry) <= time.Minute {
		return corepipeline.Next[maildto.OAuthToken]()
	}
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	return corepipeline.Return(state.Token, false)
}

func (s *oauthStrategy) refreshCredential(ctx context.Context, state *flows.Credential) corepipeline.Outcome[maildto.OAuthToken] {
	if utils.IsNull(s.oauth) || utils.IsNull(s.cipher) || utils.IsNull(s.credentials) {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrOAuthUnavailable)
	}
	strategy, err := s.oauth.Find(state.Provider)
	if err != nil || utils.IsNull(strategy) {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrOAuthUnavailable)
	}
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	token, err := strategy.Refresh(ctx, state.Token)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	encrypted, err := s.cipher.Seal(token)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	if err := s.credentials.Update(ctx, entity.OAuthCredential{ConnectionID: state.ConnectionID, Ciphertext: encrypted, UpdatedAt: time.Now().UTC()}); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	return corepipeline.Return(token, true)
}
