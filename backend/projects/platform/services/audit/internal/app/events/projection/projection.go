package projection

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/identity"
	validator "grovehub/services/audit/internal/app/validators/events"
)

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}

// versionedKey includes the publishing service in the logical identity.
func versionedKey(entry entity.Activity) []any {
	return []any{
		entry.ProjectID, entry.TenantID, entry.Source, entry.AssetType, entry.AssetID,
		entry.AuditType, entry.Operation, entry.AssetVersion,
	}
}

// finalizeProjection computes storage identity only after schema validation and
// redaction. Projectors supply their own canonical semantic fields; the original
// delivery event ID is deliberately excluded from logical identity.
func finalizeProjection(entry entity.Activity, keyFields []any, semanticFields ...any) (entity.Activity, error) {
	key, err := json.Marshal(keyFields)
	if err != nil {
		return entity.Activity{}, validator.ErrInvalidEvent
	}

	semantic, err := json.Marshal(append([]any{string(key)}, semanticFields...))
	if err != nil {
		return entity.Activity{}, validator.ErrInvalidEvent
	}

	digest := sha256.Sum256(semantic)
	entry.AuditID = identity.FromKey(key)
	entry.SemanticHash = hex.EncodeToString(digest[:])
	return entry, nil
}
