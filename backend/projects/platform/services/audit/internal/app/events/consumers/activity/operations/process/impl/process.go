package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/audit/internal/app/constants/error"
	eventconstants "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/flows"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies"
)

type operation struct{ strategy strategies.ProcessStrategy }

var _ process.Operation = (*operation)(nil)

func New(strategy strategies.ProcessStrategy) process.Operation {
	return &operation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *operation) Process(ctx context.Context, eventType string, message messaging.Message) (string, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return eventconstants.Retry, coreerrors.NewError(errorconstants.Internal)
	}
	state := &flows.Process{EventType: eventType, Message: message, Outcome: eventconstants.Retry}
	outcome, _, err := corepipeline.RunService(ctx, state,
		operation.strategy.Project,
		operation.strategy.VerifyDelivery,
		operation.strategy.Persist,
	)
	if err != nil {
		return state.Outcome, err
	}
	return outcome, nil
}
