package helpers

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	resource "grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
)

func TransitionOperation(before *resource.Snapshot, after resource.Snapshot) (string, bool) {
	if after.Role == nil || after.Account != nil {
		return "", false
	}
	operation := eventconstants.Created
	if before == nil {
		if after.Version != 1 || len(after.Role.Permissions) != 0 {
			return "", false
		}
	} else {
		operation = eventconstants.Updated
		if utils.IsNotEqual(before.ID, after.ID) || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || before.Role == nil || before.Account != nil || utils.IsNotEqual(before.Role.Status, domainconstants.RoleInactive) || !slices.Equal(before.Role.Permissions, after.Role.Permissions) {
			return "", false
		}
	}
	return operation, true
}
