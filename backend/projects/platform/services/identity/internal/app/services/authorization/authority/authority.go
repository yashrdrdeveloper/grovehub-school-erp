package authority

import (
	"context"
	"errors"
)

var ErrScopeRequired = errors.New("authority transaction requires tenant scope")

// Locker serializes authority mutations for a tenant. All future role activation,
// assignment, grant and entitlement mutation paths must share this protocol.
type Locker interface {
	Run(ctx context.Context, tenantID string, operation func(context.Context) error) error
}

var ErrLastAdministrator = errors.New("tenant must retain an effective administrator")
var ErrBootstrapRequired = errors.New("tenant has no effective administrator; controlled bootstrap required")

// AdministratorReader counts active accounts with all recovery capabilities.
type AdministratorReader interface {
	Count(ctx context.Context, tenantID string) (int64, error)
}

// Guard is an internal transaction invariant, not authorization or approval.
// The operation must use the supplied transaction context, affect only this
// tenant, and return every error. Callers must propagate the guard's error.
type Guard interface {
	Run(ctx context.Context, tenantID string, operation func(context.Context) error) error
}

var ErrLockOrder = errors.New("global authority guard requires a fresh transaction")

// GlobalGuard is an internal invariant for capability and entitlement writers.
// It does not authorize a caller or expose arbitrary SQL through a service.
type GlobalGuard interface {
	Run(ctx context.Context, operation func(context.Context) error) error
}
