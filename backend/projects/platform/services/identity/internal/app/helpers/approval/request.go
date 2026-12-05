package approval

import approvalconstants "grovehub/services/identity/internal/app/constants/approval"

func IsKnownRequestType(value approvalconstants.RequestType) bool {
	switch value {
	case approvalconstants.RoleAccess, approvalconstants.PermissionAccess, approvalconstants.RoleAssignmentChange, approvalconstants.RolePermissionChange, approvalconstants.FeatureFlagChange, approvalconstants.PolicyChange, approvalconstants.RoleLifecycleChange, approvalconstants.AccountLifecycleChange:
		return true
	default:
		return false
	}
}
