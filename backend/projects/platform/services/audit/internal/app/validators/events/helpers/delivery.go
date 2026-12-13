package helpers

import (
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
)

func DeliveryType(metadata map[string]string) string {
	kind := metadata[events.EventTypeMetadata]
	if !ValidEventType(kind) {
		return events.InvalidEventType
	}
	return kind
}

func MatchesDelivery(entry entity.Activity, metadata map[string]string) bool {
	if !utils.IsNotEmpty(entry.ProjectID) || !utils.IsNotEmpty(entry.TenantID) ||
		!utils.IsNotEmpty(entry.SourceEventID) || !utils.IsNotEmpty(entry.Source) || !ValidEventType(entry.AuditType) {
		return false
	}
	expected := map[string]string{
		events.ScopeLevelMetadata: string(scope.Tenant), events.ProjectIDMetadata: entry.ProjectID,
		events.TenantIDMetadata: entry.TenantID, events.EventIDMetadata: entry.SourceEventID,
		events.EventTypeMetadata: entry.AuditType, events.SourceMetadata: entry.Source,
		messaging.ProducerSourceMetadata: entry.Source,
	}
	for key := range metadata {
		lower := strings.ToLower(key)
		if _, protected := expected[lower]; protected && key != lower {
			return false
		}
	}
	for key, value := range expected {
		if metadata[key] != value {
			return false
		}
	}
	return true
}
