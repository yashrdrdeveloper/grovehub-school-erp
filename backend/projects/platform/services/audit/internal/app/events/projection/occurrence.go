package projection

import (
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	"encoding/json"

	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/entity"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

func projectOccurrence(raw []byte) (entity.Activity, error) {
	event, err := eventValidator.Occurrence(raw)
	if err != nil {
		return entity.Activity{}, err
	}

	data := event.Data
	identity := any(data.OccurrenceID)
	occurrence := &data.OccurrenceID

	if data.AssetVersion > 0 {
		identity = data.AssetVersion
		occurrence = nil
	}

	entry := entity.Activity{
		ProjectID:        event.ProjectID,
		SourceEventID:    event.EventID,
		TenantID:         data.TenantID,
		AssetType:        data.AssetType,
		AssetID:          data.AssetID,
		AuditType:        eventtypes.ActivityOccurred,
		Operation:        data.Operation,
		Source:           data.Source,
		OccurrenceID:     occurrence,
		AssetVersion:     data.AssetVersion,
		ActorID:          optionalID(data.ActorID),
		PersonID:         optionalID(data.PersonID),
		SubjectAccountID: optionalID(data.SubjectAccountID),
		Data:             json.RawMessage("{}"),
		OccurredAt:       data.OccurredAt.UTC(),
	}

	key := []any{
		event.ProjectID, data.TenantID, data.Source, data.AssetType,
		data.AssetID, eventtypes.ActivityOccurred, data.Operation, identity,
	}
	return finalizeProjection(entry, key, data.ActorID, data.PersonID, data.SubjectAccountID, entry.OccurredAt)
}

// VersionEventID preserves the producer-facing deterministic ID helper.
func VersionEventID(projectID string, data client.Activity) string {
	return validationhelpers.VersionEventID(projectID, data)
}
