package authorization

import (
	"grovehub/libs/core/utils"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

// CanDelegateToTenant denies unknown or unclassified permissions by default.
// Holding a delegable permission is separately verified by the approval flow.
func CanDelegateToTenant(code authconstants.PermissionCode) bool {
	definition, known := FindPermission(code)
	return known && utils.IsEqual(definition.Delegation, authconstants.TenantDelegable)
}

// IsDelegationCandidate validates a code's shape, not its registration or grant.
// Dynamic codes must additionally be resolved against authoritative tenant ownership.
func IsDelegationCandidate(code authconstants.PermissionCode) bool {
	return CanDelegateToTenant(code) || utils.IsNotEmpty(ProjectCodeOwner(string(code)))
}
