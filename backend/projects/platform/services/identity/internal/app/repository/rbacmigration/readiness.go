package rbacmigration

import (
	"context"
	"errors"
)

var ErrNotReady = errors.New("tenant RBAC provisioning is not ready")

// Readiness is a necessary provisioning gate, not authorization or proof that
// every tenant account has its final role configuration.
type Readiness interface {
	Require(ctx context.Context, tenantID string) error
}
