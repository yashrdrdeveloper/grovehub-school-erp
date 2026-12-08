package impl

import (
	"context"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"time"

	corepipeline "grovehub/libs/core/pipeline"
	maildto "grovehub/services/integration/internal/app/providers/mailprovider/dto"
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
	connection, err := s.repository.GetByID(ctx, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	if connection.Status != domainconstants.Active || connection.Provider != state.Provider {
		return corepipeline.Fail[maildto.OAuthToken](connectionhelpers.ErrConnectionInactive)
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
	encrypted, err := s.repository.Credential(ctx, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	token, err := s.cipher.Open(encrypted)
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
	strategy, err := s.oauth.Find(state.Provider)
	if err != nil {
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
	if err := s.repository.UpdateCredential(ctx, state.ConnectionID, encrypted); err != nil {
		return corepipeline.Fail[maildto.OAuthToken](err)
	}
	return corepipeline.Return(token, true)
}
