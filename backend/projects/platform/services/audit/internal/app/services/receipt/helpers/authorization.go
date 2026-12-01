package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
	servicehelpers "grovehub/services/audit/internal/app/services/helpers"
)

func Authorize(ctx context.Context, target scope.Target, permission string) (scope.Execution, error) {
	return servicehelpers.AuthorizeWorkload(ctx, target, scope.Tenant, permission, definitions.ReceiptDenied)
}
