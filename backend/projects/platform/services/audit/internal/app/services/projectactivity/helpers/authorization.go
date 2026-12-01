package helpers

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
)

func Authorize(ctx context.Context, projectID string, permission string) (scope.Execution, error) {
	if ctx == nil || ctx.Err() != nil || utils.ValidateUUID(projectID) != nil {
		return scope.Execution{}, coreerrors.NewError(definitions.ProjectActivityDenied)
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Project, ProjectID: projectID}, permission)
	if err != nil || execution.PrincipalType != scope.Workload || utils.ValidateUUID(execution.WorkloadID) != nil ||
		scope.ValidateExecution(execution) != nil {
		return scope.Execution{}, coreerrors.NewError(definitions.ProjectActivityDenied)
	}
	return execution, nil
}
