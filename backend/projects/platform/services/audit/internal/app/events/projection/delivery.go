package projection

import (
	"strings"

	"grovehub/libs/platform/scope"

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
		case events.ScopeLevelMetadata, events.ProjectIDMetadata, events.TenantIDMetadata, events.EventIDMetadata, events.SourceMetadata, events.EventTypeMetadata, messaging.ProducerSourceMetadata:
			if key != strings.ToLower(key) {
				return false
			}
		}
	}
	// Every published event must have passed the owning service policy.
	// Never infer trusted provenance from the payload alone.
	if entry.Source == "" || metadata[events.SourceMetadata] != entry.Source || metadata[messaging.ProducerSourceMetadata] != entry.Source {
		return false
	}
	return metadata[events.ScopeLevelMetadata] == string(scope.Tenant) &&
		metadata[events.ProjectIDMetadata] == entry.ProjectID &&
		metadata[events.TenantIDMetadata] == entry.TenantID &&
		metadata[events.EventIDMetadata] == entry.SourceEventID &&
		metadata[events.EventTypeMetadata] == entry.AuditType
}
