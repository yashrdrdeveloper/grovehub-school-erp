package helpers

import (
	kind "grovehub/services/identity/internal/app/constants/approval"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
)

func EventContract(operation kind.RequestType, before approvaldto.ResourceSnapshot, after approvaldto.ResourceSnapshot) (string, string, string, bool) {
	switch operation {
	case kind.RoleLifecycleChange, kind.RolePermissionChange:
		if before.Role != nil && after.Role != nil && before.Account == nil && after.Account == nil {
			return eventconstants.AssetRole, eventconstants.RoleChanged, eventconstants.RoleChangedTopic, true
		}
	case kind.RoleAssignmentChange, kind.AccountLifecycleChange:
		if before.Account != nil && after.Account != nil && before.Role == nil && after.Role == nil {
			return eventconstants.AssetAccount, eventconstants.AccountAuthorityChanged, eventconstants.AccountAuthorityChangedTopic, true
		}
	}
	return "", "", "", false
}
