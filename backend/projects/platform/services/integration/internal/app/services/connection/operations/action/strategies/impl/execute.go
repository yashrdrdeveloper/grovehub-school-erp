package impl

import (
	"context"
	"encoding/json"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	providerhelpers "grovehub/services/integration/internal/app/adapters/helpers"
	mailconstants "grovehub/services/integration/internal/app/adapters/mail/constants"
	maildto "grovehub/services/integration/internal/app/adapters/mail/dto"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/action/flows"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

func (s *actionStrategy) ExecuteAction(ctx context.Context, tenantID, connectionID string, action providerdto.Action, input json.RawMessage) (any, error) {
	return s.executeAction(ctx, tenantID, connectionID, action, input, "")
}

// @ChainOfResponsibility
func (s *actionStrategy) executeAction(ctx context.Context, tenantID, connectionID string, action providerdto.Action, input json.RawMessage, deliveryID string) (any, error) {
	state := flows.Action{TenantID: tenantID, ConnectionID: connectionID, Action: action, Input: input, DeliveryID: deliveryID}
	result, _, err := corepipeline.RunService(ctx, &state, s.loadAction, s.authenticateAction, s.dispatchAction)
	return result, err
}

func (s *actionStrategy) loadAction(ctx context.Context, state *flows.Action) corepipeline.Outcome[any] {
	if err := connectionhelpers.RequireConnectionOwner(ctx, state.TenantID, false); err != nil {
		return corepipeline.Fail[any](err)
	}
	if utils.IsNull(s) || utils.IsNull(s.repository) {
		return corepipeline.Fail[any](providerhelpers.ErrProviderUnavailable)
	}
	connection, err := s.repository.Get(ctx, state.TenantID, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if err := connectionhelpers.RequireActorOwnsConnection(ctx, connection.OwnerGID); err != nil {
		return corepipeline.Fail[any](err)
	}
	if connection.Status != domainconstants.Active {
		return corepipeline.Fail[any](connectionhelpers.ErrConnectionInactive)
	}
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, connection.TenantID)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if utils.IsNull(s.actions) || len(s.actions.Actions(connection.Provider)) == 0 || utils.IsNull(s.validator) {
		return corepipeline.Fail[any](providerhelpers.ErrProviderUnavailable)
	}
	input, err := coreannotation.Process(connectionvalidator.ActionInput{TenantID: state.TenantID, ResourceID: state.ConnectionID, Action: state.Action}, s.validator.ActionRules())
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	state.Action = input.Action
	state.Connection = connection
	state.Generation = generation
	return corepipeline.Next[any]()
}

func (s *actionStrategy) authenticateAction(ctx context.Context, state *flows.Action) corepipeline.Outcome[any] {
	if utils.IsNull(s.tokens) {
		return corepipeline.Fail[any](providerhelpers.ErrProviderUnavailable)
	}
	token, err := s.tokens.ValidProviderToken(ctx, state.ConnectionID, state.Connection.Provider)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if token.AccessToken == "" {
		return corepipeline.Fail[any](errors.New(errorconstants.ProviderAuthenticationUnavailableMessage))
	}
	state.Session = providerdto.Session{
		ConnectionID: state.ConnectionID,
		ProviderID:   state.Connection.Provider,
		AccessToken:  token.AccessToken,
	}
	return corepipeline.Next[any]()
}

func (s *actionStrategy) dispatchAction(ctx context.Context, state *flows.Action) corepipeline.Outcome[any] {
	if err := connectionhelpers.RequireSameGeneration(ctx, state.Connection.TenantID, state.Generation); err != nil {
		return corepipeline.Fail[any](err)
	}
	if state.Action == mailconstants.MailSend {
		var request maildto.Send
		if err := providerhelpers.DecodeStrictActionInput(state.Input, &request); err != nil {
			return corepipeline.Fail[any](err)
		}
		if _, err := coreannotation.Process(request, s.validator.MailSendRules()); err != nil {
			return corepipeline.Fail[any](providerhelpers.ErrInvalidActionInput)
		}
	}
	send := func() (any, error) {
		return s.actions.Execute(ctx, state.Session, state.Action, state.Input)
	}
	var result any
	var err error
	if state.DeliveryID != "" {
		result, err = s.delivery.Dispatch(ctx, state.TenantID, state.DeliveryID, state.Input, send)
	} else {
		result, err = send()
	}
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	return corepipeline.Return[any](result, false)
}
