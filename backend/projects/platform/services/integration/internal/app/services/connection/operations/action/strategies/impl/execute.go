package impl

import (
	"context"
	"encoding/json"
	"errors"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	corepipeline "grovehub/libs/core/pipeline"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
	"grovehub/services/integration/internal/app/services/connection/operations/action/flows"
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
	connection, err := s.repository.Get(ctx, state.TenantID, state.ConnectionID)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if connection.Status != domainconstants.Active {
		return corepipeline.Fail[any](connectionhelpers.ErrConnectionInactive)
	}
	generation, err := connectionhelpers.RequireTenantGeneration(ctx, connection.TenantID)
	if err != nil {
		return corepipeline.Fail[any](err)
	}
	if s.actions == nil || len(s.actions.Actions(connection.Provider)) == 0 {
		return corepipeline.Fail[any](providerhelpers.ErrProviderUnavailable)
	}
	state.Connection = connection
	state.Generation = generation
	return corepipeline.Next[any]()
}

func (s *actionStrategy) authenticateAction(ctx context.Context, state *flows.Action) corepipeline.Outcome[any] {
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
