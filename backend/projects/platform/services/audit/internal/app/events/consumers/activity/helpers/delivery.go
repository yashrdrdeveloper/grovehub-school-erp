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
	if entry.ProjectID == "" || entry.TenantID == "" || entry.SourceEventID == "" {
		return false
	}
	for key := range metadata {
		switch strings.ToLower(key) {
		case "scope-level", "project-id", "tenant-id", "event-id", "source", messaging.ProducerSourceMetadata:
			if key != strings.ToLower(key) {
				return false
			}
		}
	}
	// Occurrence publication supplies a source checked against its configured
	// producer policy. Reject missing or inconsistent provenance metadata.
	if entry.AuditType == events.ActivityOccurred &&
		(entry.Source == "" || metadata["source"] != entry.Source || metadata[messaging.ProducerSourceMetadata] != entry.Source) {
		return false
	}
	return metadata["scope-level"] == "TENANT" &&
		metadata["project-id"] == entry.ProjectID &&
		metadata["tenant-id"] == entry.TenantID &&
		metadata["event-id"] == entry.SourceEventID
}
