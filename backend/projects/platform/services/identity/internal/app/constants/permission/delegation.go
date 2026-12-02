package permission

import "grovehub/libs/core/utils"

// DelegationScope is code-owned policy, never supplied by a tenant or role.
type DelegationScope string

const (
	PlatformOnly    DelegationScope = "PLATFORM_ONLY"
	TenantDelegable DelegationScope = "TENANT_DELEGABLE"
)

// CanDelegateToTenant denies unknown or unclassified permissions by default.
// Holding a delegable permission is separately verified by the approval flow.
func CanDelegateToTenant(code Code) bool {
	definition, known := Find(code)
	return known && utils.IsEqual(definition.Delegation, TenantDelegable)
}

// MaxRolePermissions bounds input independently of the built-in catalog size.
const MaxRolePermissions = 500

// IsDelegationCandidate validates a code's shape, not its registration or grant.
// Dynamic codes must additionally be resolved against authoritative tenant ownership.
func IsDelegationCandidate(code Code) bool {
	return CanDelegateToTenant(code) || utils.IsNotEmpty(ProjectCodeOwner(string(code)))
}
