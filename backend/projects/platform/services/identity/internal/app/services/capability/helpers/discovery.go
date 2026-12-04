package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	capabilityconstants "grovehub/services/identity/internal/app/constants/capability"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

// Only advertise routes that actually exist and are not blocked. These are
// UI hints, not resource-specific authorization or approval eligibility.
func Actions(effective []permission.Code) map[string]bool {
	patterns := map[string]string{
		capabilityconstants.AuditSearch:             routepolicy.AuditTenantSearch,
		capabilityconstants.AccountSearch:           routepolicy.AccountSearch,
		capabilityconstants.AccountView:             routepolicy.AccountGet,
		capabilityconstants.AccountCreate:           routepolicy.AccountCreate,
		capabilityconstants.AccountUpdate:           routepolicy.AccountUpdate,
		capabilityconstants.AccountResendInvitation: routepolicy.AccountResend,
		capabilityconstants.RoleSearch:              routepolicy.RoleSearch,
		capabilityconstants.RoleView:                routepolicy.RoleGet,
		capabilityconstants.RoleCreate:              routepolicy.RoleCreate,
		capabilityconstants.RoleUpdate:              routepolicy.RoleUpdate,
		capabilityconstants.RolePermissionsView:     routepolicy.RolePermissions,
		capabilityconstants.RolePermissionsSubmit:   routepolicy.ApprovalPermissions,
		capabilityconstants.AccountRolesView:        routepolicy.AccountRoleGet,
		capabilityconstants.AccountRolesSubmit:      routepolicy.ApprovalAssignments,
		capabilityconstants.PermissionCatalog:       routepolicy.CapabilityPermissions,
	}
	actions := make(map[string]bool, len(patterns)+5)
	for name, pattern := range patterns {
		rule, known := routepolicy.Lookup(pattern)
		actions[name] = known && !rule.BlockedUntilCutover && !utils.IsEmpty(rule.Permission) && slices.Contains(effective, rule.Permission)
	}
	actions[capabilityconstants.AccountSuspendRequest] = slices.Contains(effective, permission.AccountSuspend)
	actions[capabilityconstants.AccountActivateRequest] = slices.Contains(effective, permission.AccountActivate)
	actions[capabilityconstants.AccountDeactivateRequest] = slices.Contains(effective, permission.AccountDeactivate)
	actions[capabilityconstants.RoleActivateRequest] = slices.Contains(effective, permission.RoleUpdate)
	actions[capabilityconstants.RoleDeactivateRequest] = slices.Contains(effective, permission.RoleDeactivate)
	return actions
}
