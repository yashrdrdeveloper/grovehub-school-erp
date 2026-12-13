package helpers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"grovehub/libs/core/utils"
	apperrors "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/activity"
	eventvalidator "grovehub/services/audit/internal/app/validators/events"
)

func Project(ctx context.Context, kind string, raw []byte, validator eventvalidator.EventValidator, mapper activity.ActivityMapper) (entity.Activity, error) {
	if utils.IsNull(ctx) {
		return entity.Activity{}, apperrors.ErrInvalidEvent
	}
	if err := ctx.Err(); err != nil {
		return entity.Activity{}, err
	}
	if kind != events.ActivityOccurred || utils.IsNull(validator) || utils.IsNull(mapper) {
		return entity.Activity{}, apperrors.ErrInvalidEvent
	}
	event, err := validator.Occurrence(raw)
	if err != nil {
		return entity.Activity{}, err
	}
	data := event.Data
	identityValue := any(data.OccurrenceID)
	occurrence := &data.OccurrenceID
	if data.AssetVersion > 0 {
		identityValue = data.AssetVersion
		occurrence = nil
	}
	entry := mapper.FromEvent(event)
	entry.OccurrenceID = occurrence
	key, err := json.Marshal([]any{event.ProjectID, data.TenantID, data.Source, data.AssetType, data.AssetID, events.ActivityOccurred, data.Operation, identityValue})
	if err != nil {
		return entity.Activity{}, apperrors.ErrInvalidEvent
	}
	semantic, err := json.Marshal(append([]any{string(key)}, data.ActorID, data.PersonID, data.SubjectAccountID, data.Data, entry.OccurredAt))
	if err != nil {
		return entity.Activity{}, apperrors.ErrInvalidEvent
	}
	digest := sha256.Sum256(semantic)
	entry.AuditID = fromKey(key)
	entry.SemanticHash = hex.EncodeToString(digest[:])
	return entry, nil
}
