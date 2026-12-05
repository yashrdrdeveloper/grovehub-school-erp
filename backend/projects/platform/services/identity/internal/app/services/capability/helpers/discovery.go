package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

// Only advertise routes that actually exist and are not blocked. These are
// UI hints, not resource-specific authorization or approval eligibility.
func Actions(effective []authconstants.PermissionCode) map[string]bool {
	patterns := map[string]string{
		authconstants.ActionAuditSearch:             routepolicy.AuditTenantSearch,
		authconstants.ActionAccountSearch:           routepolicy.AccountSearch,
		authconstants.ActionAccountView:             routepolicy.AccountGet,
		authconstants.ActionAccountCreate:           routepolicy.AccountCreate,
		authconstants.ActionAccountUpdate:           routepolicy.AccountUpdate,
		authconstants.ActionAccountResendInvitation: routepolicy.AccountResend,
		authconstants.ActionRoleSearch:              routepolicy.RoleSearch,
		authconstants.ActionRoleView:                routepolicy.RoleGet,
		authconstants.ActionRoleCreate:              routepolicy.RoleCreate,
		authconstants.ActionRoleUpdate:              routepolicy.RoleUpdate,
		authconstants.ActionRolePermissionsView:     routepolicy.RolePermissions,
		authconstants.ActionRolePermissionsSubmit:   routepolicy.ApprovalPermissions,
		authconstants.ActionAccountRolesView:        routepolicy.AccountRoleGet,
		authconstants.ActionAccountRolesSubmit:      routepolicy.ApprovalAssignments,
		authconstants.ActionPermissionCatalog:       routepolicy.CapabilityPermissions,
	}
	actions := make(map[string]bool, len(patterns)+5)
	for name, pattern := range patterns {
		rule, known := routepolicy.Lookup(pattern)
		actions[name] = known && !rule.BlockedUntilCutover && !utils.IsEmpty(rule.Permission) && slices.Contains(effective, rule.Permission)
	}
	actions[authconstants.ActionAccountSuspendRequest] = slices.Contains(effective, authconstants.AccountSuspend)
	actions[authconstants.ActionAccountActivateRequest] = slices.Contains(effective, authconstants.AccountActivate)
	actions[authconstants.ActionAccountDeactivateRequest] = slices.Contains(effective, authconstants.AccountDeactivate)
	actions[authconstants.ActionRoleActivateRequest] = slices.Contains(effective, authconstants.RoleUpdate)
	actions[authconstants.ActionRoleDeactivateRequest] = slices.Contains(effective, authconstants.RoleDeactivate)
	return actions
}
