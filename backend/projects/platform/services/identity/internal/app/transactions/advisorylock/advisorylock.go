package advisorylock

import "context"

// Locker acquires transaction-scoped advisory locks required by Identity persistence workflows.
// Callers must invoke these methods from an active Core UnitOfWork transaction.
type Locker interface {
	GlobalShared(ctx context.Context) error
	GlobalExclusive(ctx context.Context) error
	Tenant(ctx context.Context, tenantID string) error
	RBACProvision(ctx context.Context) error
	ApprovalPolicyProvisioning(ctx context.Context) error
	BootstrapAdministrator(ctx context.Context) error
}
