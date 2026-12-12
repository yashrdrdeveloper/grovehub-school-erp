package impl

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth/flows"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @ChainOfResponsibility
func (s *oauthStrategy) BeginOAuth(ctx context.Context, tenantID, id string) (connectiondto.OAuthStart, error) {
	state := flows.Begin{TenantID: tenantID, ID: id}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadBegin, s.prepareBegin, s.issueState)
	return result, err
}

func (s *oauthStrategy) loadBegin(ctx context.Context, state *flows.Begin) corepipeline.Outcome[connectiondto.OAuthStart] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.repository) || utils.IsNull(s.validator) {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthUnavailable)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ID)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	if connection.Status != domainconstants.PendingSetup {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrInvalidConnection)
	}
	if connection.TenantID != state.TenantID {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthInvalid)
	}
	input, err := coreannotation.Process(connectionvalidator.PairInput{TenantID: state.TenantID, ResourceID: state.ID}, s.validator.BeginOAuthRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	state.TenantID, state.ID = input.TenantID, input.ResourceID
	state.Connection = connection
	return corepipeline.Next[connectiondto.OAuthStart]()
}

func (s *oauthStrategy) prepareBegin(ctx context.Context, state *flows.Begin) corepipeline.Outcome[connectiondto.OAuthStart] {
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, state.Connection.TenantID)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthInvalid)
	}
	if utils.IsNull(s) || utils.IsNull(s.oauth) {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthUnavailable)
	}
	strategy, err := s.oauth.Find(state.Connection.Provider)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthUnavailable)
	}
	if utils.IsNull(strategy) {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthUnavailable)
	}
	state.Generation = generation
	state.Strategy = strategy
	return corepipeline.Next[connectiondto.OAuthStart]()
}

func (s *oauthStrategy) issueState(ctx context.Context, state *flows.Begin) corepipeline.Outcome[connectiondto.OAuthStart] {
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	raw := base64.RawURLEncoding.EncodeToString(nonce)
	var projectID *string
	if execution, ok := scope.From(ctx); ok {
		project := execution.Target.ProjectID
		projectID = &project
	}
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.Connection.TenantID, false); err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, state.Connection.OwnerGID); err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	if execution, ok := scope.From(ctx); ok && projectID == nil || (ok && *projectID != execution.Target.ProjectID) {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthInvalid)
	}
	if utils.IsNull(s) || utils.IsNull(s.states) {
		return corepipeline.Fail[connectiondto.OAuthStart](connectionhelpers.ErrOAuthUnavailable)
	}
	err := s.states.Create(ctx, entity.OAuthState{
		ProjectID:         projectID,
		Hash:              hashState(raw),
		ConnectionID:      state.ID,
		SessionGeneration: state.Generation,
		ExpiresAt:         time.Now().UTC().Add(10 * time.Minute),
	})
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthStart](err)
	}
	return corepipeline.Return(connectiondto.OAuthStart{AuthorizationURL: state.Strategy.AuthorizationURL(raw)}, true)
}
