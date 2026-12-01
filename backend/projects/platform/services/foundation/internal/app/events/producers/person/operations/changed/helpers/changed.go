package helpers

import (
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// HasChanged makes eligibility explicit and suppresses replay, no-op and read events.
func HasChanged(change eventflows.Change) bool {
	switch change.Operation {
	case foundationevents.Created:
		return change.Old == nil && change.New != nil
	case foundationevents.Updated, foundationevents.Deactivated:
		return change.Old != nil && change.New != nil && change.Old.Version != change.New.Version
	default:
		return false
	}
}
