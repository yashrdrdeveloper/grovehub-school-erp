package impl

import (
	kind "grovehub/services/identity/internal/app/constants/approval"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
)

func eventContract(operation kind.RequestType, before changed.Snapshot, after changed.Snapshot) (string, string, string, error) {
	switch operation {
	case kind.RoleLifecycleChange, kind.RolePermissionChange:
		if before.Role != nil && after.Role != nil && before.Account == nil && after.Account == nil {
			return eventconstants.AssetRole, eventconstants.RoleChanged, eventconstants.RoleChangedTopic, nil
		}
	case kind.RoleAssignmentChange, kind.AccountLifecycleChange:
		if before.Account != nil && after.Account != nil && before.Role == nil && after.Role == nil {
			return eventconstants.AssetAccount, eventconstants.AccountAuthorityChanged, eventconstants.AccountAuthorityChangedTopic, nil
		}
	}
	return "", "", "", ErrInvalid
}
