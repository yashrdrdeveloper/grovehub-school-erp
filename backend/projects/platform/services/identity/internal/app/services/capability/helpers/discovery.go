package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
	routepolicyhelpers "grovehub/services/identity/internal/app/services/security/operations/routepolicy/helpers"
)

// Only advertise routes that actually exist and are not blocked. These are
// UI hints, not resource-specific authorization or approval eligibility.
func Actions(effective []authconstants.PermissionCode) map[string]bool {
	patterns := map[string]string{
		authconstants.ActionAccountSearch:           routepolicyconstants.AccountSearch,
		authconstants.ActionAccountView:             routepolicyconstants.AccountGet,
		authconstants.ActionAccountCreate:           routepolicyconstants.AccountCreate,
		authconstants.ActionAccountUpdate:           routepolicyconstants.AccountUpdate,
		authconstants.ActionAccountResendInvitation: routepolicyconstants.AccountResend,
		authconstants.ActionRoleSearch:              routepolicyconstants.RoleSearch,
		authconstants.ActionRoleView:                routepolicyconstants.RoleGet,
		authconstants.ActionRoleCreate:              routepolicyconstants.RoleCreate,
		authconstants.ActionRoleUpdate:              routepolicyconstants.RoleUpdate,
		authconstants.ActionRolePermissionsView:     routepolicyconstants.RolePermissions,
		authconstants.ActionRolePermissionsSubmit:   routepolicyconstants.ApprovalPermissions,
		authconstants.ActionAccountRolesView:        routepolicyconstants.AccountRoleGet,
		authconstants.ActionAccountRolesSubmit:      routepolicyconstants.ApprovalAssignments,
		authconstants.ActionPermissionCatalog:       routepolicyconstants.CapabilityPermissions,
	}
	actions := make(map[string]bool, len(patterns)+5)
	for name, pattern := range patterns {
		rule, known := routepolicyhelpers.Lookup(pattern)
		actions[name] = known && !rule.BlockedUntilCutover && !utils.IsEmpty(rule.Permission) && slices.Contains(effective, rule.Permission)
	}
	actions[authconstants.ActionAccountSuspendRequest] = slices.Contains(effective, authconstants.AccountSuspend)
	actions[authconstants.ActionAccountActivateRequest] = slices.Contains(effective, authconstants.AccountActivate)
	actions[authconstants.ActionAccountDeactivateRequest] = slices.Contains(effective, authconstants.AccountDeactivate)
	actions[authconstants.ActionRoleActivateRequest] = slices.Contains(effective, authconstants.RoleUpdate)
	actions[authconstants.ActionRoleDeactivateRequest] = slices.Contains(effective, authconstants.RoleDeactivate)
	return actions
}
