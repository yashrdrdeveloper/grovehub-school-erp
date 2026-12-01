package helpers

import (
	"strings"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/infrastructure/client/messaging"
)

// MatchesDelivery checks the broker's canonical ownership metadata against
// the projected envelope. Neither the payload nor an alias may override it.
func MatchesDelivery(entry entity.Activity, metadata map[string]string) bool {
	if entry.ProjectID == "" || entry.TenantID == "" || entry.SourceEventID == "" || !ValidEventType(entry.AuditType) {
		return false
	}
	for key := range metadata {
		switch strings.ToLower(key) {
		case "scope-level", "project-id", "tenant-id", "event-id", "source", events.EventTypeMetadata, messaging.ProducerSourceMetadata:
			if key != strings.ToLower(key) {
				return false
			}
		}
	}
	// Every published event must have passed the owning service policy.
	// Never infer trusted provenance from the payload alone.
	if entry.Source == "" || metadata["source"] != entry.Source || metadata[messaging.ProducerSourceMetadata] != entry.Source {
		return false
	}
	return metadata["scope-level"] == "TENANT" &&
		metadata["project-id"] == entry.ProjectID &&
		metadata["tenant-id"] == entry.TenantID &&
		metadata["event-id"] == entry.SourceEventID &&
		metadata[events.EventTypeMetadata] == entry.AuditType
}
