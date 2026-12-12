package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/audit/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.ProjectActivityUnavailable)
	}
	_, _, err := corepipeline.RunService(ctx, &flows.Write{ProjectID: projectID, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Persist,
	)
	return err
}
