package prepare

import (
	"context"

	"grovehub/services/identity/client/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog"
)

func Owner(ctx context.Context) (string, error) {
	return validation.Owner(ctx)
}

func OwnerFor(ctx context.Context, capability string) (string, error) {
	return validation.OwnerFor(ctx, capability)
}

func Batch(projectID string, request projectcatalog.Request) (projectcatalog.Request, error) {
	return validation.Batch(projectID, request)
}
