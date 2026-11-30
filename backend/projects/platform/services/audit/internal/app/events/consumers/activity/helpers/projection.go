package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

var ErrInvalidEvent = validator.ErrInvalidEvent
var namespace = uuid.MustParse(validationhelpers.NamespaceID)

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}

// versionedKey preserves the logical identity of registered domain event types.
// The event type already identifies the owning service for these registrations.
func versionedKey(entry entity.Activity) []any {
	return []any{
		entry.ProjectID, entry.TenantID, entry.AssetType, entry.AssetID,
		entry.AuditType, entry.Operation, entry.AssetVersion,
	}
}

// finalizeProjection computes storage identity only after schema validation and
// redaction. Projectors supply their own canonical semantic fields; the original
// delivery event ID is deliberately excluded from logical identity.
func finalizeProjection(entry entity.Activity, keyFields []any, semanticFields ...any) (entity.Activity, error) {
	key, err := json.Marshal(keyFields)
	if err != nil {
		return entity.Activity{}, ErrInvalidEvent
	}

	semantic, err := json.Marshal(append([]any{string(key)}, semanticFields...))
	if err != nil {
		return entity.Activity{}, ErrInvalidEvent
	}

	digest := sha256.Sum256(semantic)
	entry.AuditID = uuid.NewSHA1(namespace, key).String()
	entry.SemanticHash = hex.EncodeToString(digest[:])
	return entry, nil
}
