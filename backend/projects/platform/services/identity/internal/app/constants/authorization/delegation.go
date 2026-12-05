package authorization

// DelegationScope is code-owned policy, never supplied by a tenant or role.
type DelegationScope string

const (
	PlatformOnly    DelegationScope = "PLATFORM_ONLY"
	TenantDelegable DelegationScope = "TENANT_DELEGABLE"
)

// MaxRolePermissions bounds input independently of the built-in catalog size.
const MaxRolePermissions = 500
