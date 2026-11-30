// Package authorization exposes Registry-specific live authorization and remote client configuration.
package authorization

import (
	"context"

	platformauthorization "grovehub/libs/platform/authorization"
)

// Client combines live verification with Registry tenant directory lookup.
type Client interface {
	platformauthorization.Verifier
	TenantState(ctx context.Context, projectID, tenantID string) (TenantState, error)
}

type TenantState struct {
	Active            bool
	SessionGeneration int64
}
