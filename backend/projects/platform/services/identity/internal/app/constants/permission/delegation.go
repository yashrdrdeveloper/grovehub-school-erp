package permission

// DelegationScope is code-owned policy, never supplied by a tenant or role.
type DelegationScope string

const (
	PlatformOnly DelegationScope = "PLATFORM_ONLY"
	TenantDelegable DelegationScope = "TENANT_DELEGABLE"
)

// CanDelegateToTenant denies unknown or unclassified permissions by default.
// Holding a delegable permission is separately verified by the approval flow.
func CanDelegateToTenant(code Code) bool {
	definition, known := Find(code)
	return known && definition.Delegation == TenantDelegable
}
