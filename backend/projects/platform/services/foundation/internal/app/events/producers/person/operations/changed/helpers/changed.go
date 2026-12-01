package helpers

import (
	"grovehub/libs/core/utils"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// HasChanged makes eligibility explicit and suppresses replay, no-op and read events.
func HasChanged(change eventflows.Change) bool {
	switch change.Operation {
	case foundationevents.Created:
		return utils.IsNull(change.Old) && utils.IsNotNull(change.New)
	case foundationevents.Updated, foundationevents.Deactivated:
		return utils.IsNotNull(change.Old) && utils.IsNotNull(change.New) && utils.IsNotEqual(change.Old.Version, change.New.Version)
	default:
		return false
	}
}
