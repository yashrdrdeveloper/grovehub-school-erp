package impl

import (
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	resource "grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"slices"
)

func transitionOperation(before *resource.Snapshot, after resource.Snapshot) (string, error) {
	operation := eventconstants.Created
	if before == nil {
		if after.Version != 1 || len(after.Role.Permissions) != 0 {
			return "", ErrInvalid
		}
	} else {
		operation = eventconstants.Updated
		if before.ID != after.ID || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || before.Role == nil || before.Account != nil || before.Role.Status != entity.RoleInactive || !slices.Equal(before.Role.Permissions, after.Role.Permissions) {
			return "", ErrInvalid
		}
	}
	return operation, nil
}
