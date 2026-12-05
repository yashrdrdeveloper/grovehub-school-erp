package projectcatalogvalidation

import (
	"context"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
)

// Owner resolves the authenticated project workload; browser principals are denied.
func Owner(ctx context.Context) (string, error) {
	return OwnerFor(ctx, projectcatalog.Capability)
}

func OwnerFor(ctx context.Context, capability string) (string, error) {
	if utils.IsNull(ctx) || ctx.Err() != nil {
		return "", scope.ErrDenied
	}
	if _, authenticated := session.PrincipalFrom(ctx); authenticated {
		return "", scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		utils.IsNotEqual(execution.Target.Level, scope.Project) || utils.IsNotEqual(execution.Capability, capability) ||
		utils.IsNotEqual(execution.PrincipalType, scope.Workload) || utils.IsNotEqual(execution.CallerProjectID, execution.Target.ProjectID) {
		return "", scope.ErrDenied
	}
	id, err := uuid.Parse(execution.Target.ProjectID)
	if err != nil || utils.IsEqual(id, uuid.Nil) || utils.IsNotEqual(id.String(), execution.Target.ProjectID) {
		return "", scope.ErrDenied
	}
	return id.String(), nil
}
