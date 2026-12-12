package tenantstate

import (
	"context"
	client "grovehub/services/registry/client/authorization"
)

type TenantStateOperation interface {
	TenantState(ctx context.Context, projectID, tenantID string) (client.TenantState, error)
}
