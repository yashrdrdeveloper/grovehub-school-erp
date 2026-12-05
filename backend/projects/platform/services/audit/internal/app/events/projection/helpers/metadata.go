package helpers

import (
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
)

func HasRequiredIdentity(entry entity.Activity) bool {
	return utils.IsNotEmpty(entry.ProjectID) &&
		utils.IsNotEmpty(entry.TenantID) &&
		utils.IsNotEmpty(entry.SourceEventID) &&
		utils.IsNotEmpty(entry.Source)
}

func ExpectedMetadata(entry entity.Activity) map[string]string {
	return map[string]string{
		events.ScopeLevelMetadata:        string(scope.Tenant),
		events.ProjectIDMetadata:         entry.ProjectID,
		events.TenantIDMetadata:          entry.TenantID,
		events.EventIDMetadata:           entry.SourceEventID,
		events.EventTypeMetadata:         entry.AuditType,
		events.SourceMetadata:            entry.Source,
		messaging.ProducerSourceMetadata: entry.Source,
	}
}

func HasCanonicalMetadataKeys(metadata, expected map[string]string) bool {
	for key := range metadata {
		lower := strings.ToLower(key)
		if _, protected := expected[lower]; protected && key != lower {
			return false
		}
	}

	return true
}

func MatchesMetadata(metadata, expected map[string]string) bool {
	for key, value := range expected {
		if metadata[key] != value {
			return false
		}
	}

	return true
}
