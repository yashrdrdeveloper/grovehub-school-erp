package impl

import (
	"context"
	"errors"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/internal/app/constants/authorization"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	oauthstate "grovehub/services/integration/internal/app/repository/oauthstate"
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
	if utils.IsNull(s) || utils.IsNull(s.validator) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	validated, err := coreannotation.Process(connectionvalidator.OAuthFinishInput{Provider: state.Provider, Code: state.Code, State: state.State}, s.validator.FinishOAuthRules())
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	state.Provider, state.Code, state.State = validated.Provider, validated.Code, validated.State
	var projectID *string
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Project || execution.Capability != authorization.OAuthCallbackCapability || execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID {
			return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
		}
		projectID = &execution.Target.ProjectID
	}
	if utils.IsNull(s.states) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	oauthState, err := s.states.Consume(ctx, hashState(state.State), time.Now().UTC(), projectID)
	if err != nil {
		if errors.Is(err, oauthstate.ErrNotFound) {
			return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
		}
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	state.OAuthState = oauthState
	return corepipeline.Next[connectiondto.OAuthCompletion]()
}

func (s *oauthStrategy) loadFinish(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	connection, err := s.repository.GetByID(ctx, state.OAuthState.ConnectionID)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	if connection.Provider != state.Provider || connection.Status != domainconstants.PendingSetup {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	if connectionhelpers.RequireConnectionOwner(ctx, connection.TenantID, true) != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	if connectionhelpers.RequireOAuthCallbackGeneration(ctx, connection.TenantID, state.OAuthState.ProjectID, state.OAuthState.SessionGeneration) != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthInvalid)
	}
	state.Connection = connection
	return corepipeline.Next[connectiondto.OAuthCompletion]()
}

func (s *oauthStrategy) exchange(ctx context.Context, state *flows.Finish) corepipeline.Outcome[connectiondto.OAuthCompletion] {
	if utils.IsNull(s) || utils.IsNull(s.oauth) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	strategy, err := s.oauth.Find(state.Provider)
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	if utils.IsNull(strategy) {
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
	if utils.IsNull(s.cipher) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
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
	if utils.IsNull(s) || utils.IsNull(s.unit) || utils.IsNull(s.repository) || utils.IsNull(s.credentials) || utils.IsNull(s.events) {
		return corepipeline.Fail[connectiondto.OAuthCompletion](connectionhelpers.ErrOAuthUnavailable)
	}
	err := s.unit.Run(ctx, func(tx context.Context) error {
		if err := s.repository.Activate(tx, state.Connection.ID, state.Provider, state.Mailbox); err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := s.credentials.Create(tx, entity.OAuthCredential{ConnectionID: state.Connection.ID, Ciphertext: state.Encrypted, UpdatedAt: now}); err != nil {
			return err
		}
		state.Connection.Status = domainconstants.Active
		state.Connection.ExternalID = &state.Mailbox
		state.Connection.UpdatedAt = now
		execution, ok := scope.From(tx)
		if !ok || scope.ValidateExecution(execution) != nil || utils.IsInvalidUUID(state.Connection.TenantID) {
			return connectionhelpers.ErrOAuthInvalid
		}
		activityCtx := tx
		switch execution.Target.Level {
		case scope.Project:
			if execution.Capability != authorization.OAuthCallbackCapability ||
				execution.PrincipalType != scope.Workload || state.OAuthState.ProjectID == nil ||
				execution.CallerProjectID != *state.OAuthState.ProjectID ||
				execution.Target.ProjectID != *state.OAuthState.ProjectID {
				return connectionhelpers.ErrOAuthInvalid
			}
			// The consumed OAuth state and owned Connection were verified before
			// this transaction. Narrow only this callback execution to that tenant.
			execution.Target = scope.Target{
				Level: scope.Tenant, ProjectID: *state.OAuthState.ProjectID,
				TenantID: state.Connection.TenantID,
			}
			var err error
			activityCtx, err = scope.WithVerifiedExecution(tx, execution)
			if err != nil {
				return connectionhelpers.ErrOAuthInvalid
			}
		case scope.Tenant:
			if execution.Target.TenantID != state.Connection.TenantID {
				return connectionhelpers.ErrOAuthInvalid
			}
		default:
			return connectionhelpers.ErrOAuthInvalid
		}
		return s.events.RecordActivity(activityCtx, state.Connection, eventconstants.ActivityActivated, now)
	})
	if err != nil {
		return corepipeline.Fail[connectiondto.OAuthCompletion](err)
	}
	return corepipeline.Return(connectiondto.OAuthCompletion{Status: domainconstants.Active}, true)
}
