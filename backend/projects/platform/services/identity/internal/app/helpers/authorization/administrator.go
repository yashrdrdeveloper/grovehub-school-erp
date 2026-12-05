package authorization

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

// AdministratorRecoveryCapabilities is the provisional minimum authority needed
// to maintain role grants and account assignments. It is not a role name or an
// implicit grant. Both capabilities must be effective on the same account.
func AdministratorRecoveryCapabilities() []authconstants.PermissionCode {
	return []authconstants.PermissionCode{authconstants.RolePermissionManage, authconstants.AccountRoleAssign}
}
