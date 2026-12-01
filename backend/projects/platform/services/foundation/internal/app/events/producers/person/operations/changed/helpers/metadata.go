package helpers

import (
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	personevents "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
)

func ChangedMetadata(eventID string) map[string]string {
	return map[string]string{
		foundationevents.EventIDMetadata:   eventID,
		foundationevents.EventTypeMetadata: personevents.ChangedType,
		foundationevents.SourceMetadata:     personevents.Source,
	}
}
