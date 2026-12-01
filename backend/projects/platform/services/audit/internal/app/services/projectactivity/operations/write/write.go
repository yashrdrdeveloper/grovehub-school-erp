package write

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/write/flows"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/write/strategies"
)

type WriteOperation struct {
	strategy strategies.WriteStrategy
}

func New(strategy strategies.WriteStrategy) *WriteOperation {
	return &WriteOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *WriteOperation) Write(ctx context.Context, projectID string, input dto.Input) error {
	_, _, err := corepipeline.RunService(ctx, &flows.Write{ProjectID: projectID, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Persist,
	)
	return err
}
