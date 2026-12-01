package projection

import (
	"encoding/json"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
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
		AuditType:        events.ActivityOccurred,
		Operation:        data.Operation,
		Source:           data.Source,
		OccurrenceID:     occurrence,
		AssetVersion:     data.AssetVersion,
		ActorID:          optionalID(data.ActorID),
		PersonID:         optionalID(data.PersonID),
		SubjectAccountID: optionalID(data.SubjectAccountID),
		Data:             json.RawMessage(events.EmptyObject),
		OccurredAt:       data.OccurredAt.UTC(),
	}

	key := []any{
		event.ProjectID, data.TenantID, data.Source, data.AssetType,
		data.AssetID, events.ActivityOccurred, data.Operation, identity,
	}
	return finalizeProjection(entry, key, data.ActorID, data.PersonID, data.SubjectAccountID, entry.OccurredAt)
}
