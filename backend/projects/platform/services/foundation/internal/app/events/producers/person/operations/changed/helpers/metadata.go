package helpers

import (
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

func ChangedMetadata(eventID string) map[string]string {
	return map[string]string{
		foundationevents.EventIDMetadata:   eventID,
		foundationevents.EventTypeMetadata: persondto.ChangedType,
		foundationevents.SourceMetadata:    persondto.Source,
	}
}
