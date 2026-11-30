package rbacprovision

import (
	"context"
	"errors"
)

var ErrNotReady = errors.New("tenant RBAC provisioning is not ready")

// Readiness confirms the initial normalized tenant RBAC provisioning receipt.
// It does not establish a user principal or grant permissions.
type Readiness interface {
	Require(ctx context.Context, tenantID string) error
}
