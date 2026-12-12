package process

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	errorcode "grovehub/services/audit/internal/app/constants/error"
	constants "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/flows"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies"
)

type ProcessOperation struct {
	strategy strategies.ProcessStrategy
}

func New(strategy strategies.ProcessStrategy) *ProcessOperation {
	return &ProcessOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ProcessOperation) Process(ctx context.Context, eventType string, message messaging.Message) (string, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return constants.Retry, coreerrors.NewError(errorcode.Internal)
	}
	state := &flows.Process{
		EventType: eventType,
		Message:   message,
		Outcome:   constants.Retry,
	}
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
