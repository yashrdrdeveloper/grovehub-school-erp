package evaluate

import (
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// heldByActiveRole checks tenant ownership and active role membership.
func heldByActiveRole(tenantID string, requested authconstants.PermissionCode, snapshot authorizationrepo.Snapshot) bool {
	for _, role := range snapshot.Roles {
		if !role.Active || utils.IsEmpty(role.RoleID) || utils.IsNotEqual(role.TenantID, tenantID) {
			continue
		}
		for _, granted := range role.Permissions {
			if utils.IsEqual(granted, requested) {
				return true
			}
		}
	}
	return false
}
