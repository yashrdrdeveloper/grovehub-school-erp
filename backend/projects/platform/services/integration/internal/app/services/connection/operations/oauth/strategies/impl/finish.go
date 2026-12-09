package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/flows"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @ChainOfResponsibility
func (s *oauthStrategy) FinishOAuth(ctx context.Context, provider, code, rawState string) (connectiondto.OAuthCompletion, error) {
	state := flows.Finish{Provider: provider, Code: code, State: rawState}
	result, _, err := corepipeline.RunService(ctx, &state, s.consumeState, s.loadFinish, s.exchange, s.activate)
	return result, err
}

func (s *oauthStrategy) consumeState(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	validated, err := coreannotation.Process(connectionvalidator.OAuthFinishInput{Provider: state.Provider, Code: state.Code, State: state.State}, s.validator.FinishOAuthRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	state.Provider, state.Code, state.State = validated.Provider, validated.Code, validated.State
	oauthState, err := s.repository.ConsumeOAuthState(ctx, hashState(state.State), time.Now().UTC())
	if err != nil {
		if errors.Is(err, connectionrepo.ErrOAuthStateInvalid) {
			return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
		}
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	state.OAuthState = oauthState
	return corepipeline.Next[connectiondto.OAuthCompletion]()
}

func (s *oauthStrategy) loadFinish(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	connection, err := s.repository.GetByID(ctx, state.OAuthState.ConnectionID)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	if connection.Provider != state.Provider || connection.Status != domainconstants.PendingSetup {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	if connectionhelpers.RequireOAuthCallbackGeneration(ctx, connection.TenantID, state.OAuthState.ProjectID, state.OAuthState.SessionGeneration) != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.OAuthCompletion]()
}

func (s *oauthStrategy) exchange(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	strategy, err := s.oauth.Find(state.Provider)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	token, err := strategy.Exchange(ctx, state.Code)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	if token.RefreshToken == "" {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	mailbox, err := strategy.Mailbox(ctx, token)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	if mailbox == "" || token.RefreshToken == "" {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	encrypted, err := s.cipher.Seal(token)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	state.Mailbox = mailbox
	state.Encrypted = encrypted
	return corepipeline.Next[connectiondto.OAuthCompletion]()
}

func (s *oauthStrategy) activate(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	// A provider round trip may span a tenant disable/reactivate cycle.
	// Recheck the original generation before storing credentials.
	if connectionhelpers.RequireOAuthCallbackGeneration(ctx, state.Connection.TenantID, state.OAuthState.ProjectID, state.OAuthState.SessionGeneration) != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	if err := s.repository.Activate(ctx, state.Connection.ID, state.Provider, state.Mailbox, state.Encrypted); err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	return corepipeline.Return(connectiondto.OAuthCompletion{Status: domainconstants.Active}, true)
}
