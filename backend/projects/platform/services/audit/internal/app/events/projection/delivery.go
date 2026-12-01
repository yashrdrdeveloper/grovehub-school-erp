package projection

import (
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/projection/helpers"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

// MatchesDelivery verifies canonical broker ownership and trusted producer provenance.
func MatchesDelivery(entry entity.Activity, metadata map[string]string) bool {
	if !helpers.HasRequiredIdentity(entry) || !validationhelpers.ValidEventType(entry.AuditType) {
		return false
	}

	expected := helpers.ExpectedMetadata(entry)
	return helpers.HasCanonicalMetadataKeys(metadata, expected) &&
		helpers.MatchesMetadata(metadata, expected)
}
