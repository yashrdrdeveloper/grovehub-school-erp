package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	servicehelpers "grovehub/services/audit/internal/app/services/helpers"
)

func Authorize(ctx context.Context, projectID string, permission string) (scope.Execution, error) {
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	return servicehelpers.AuthorizeWorkload(ctx, target, scope.Project, permission, definitions.ProjectActivityDenied)
}
