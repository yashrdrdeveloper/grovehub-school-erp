package projection

import (
	"encoding/json"

	"grovehub/services/audit/internal/app/entity"
)

func projectVersioned(kind string, raw []byte) (entity.Activity, error) {
	event, err := eventValidator.Versioned(kind, raw)
	if err != nil {
		return entity.Activity{}, err
	}

	data := event.Data
	entry := entity.Activity{
		ProjectID:        event.ProjectID,
		SourceEventID:    event.EventID,
		TenantID:         data.TenantID,
		AssetType:        data.AssetType,
		AssetID:          event.AggregateID,
		AuditType:        kind,
		Operation:        data.Operation,
		Source:           data.Source,
		AssetVersion:     data.AssetVersion,
		ActorID:          data.ActorID,
		PersonID:         data.PersonID,
		SubjectAccountID: data.SubjectAccountID,
		Data:             data.Data,
		OccurredAt:       event.OccurredAt.UTC(),
	}

	return finalizeProjection(entry, versionedKey(entry), entry.ActorID, entry.PersonID, entry.SubjectAccountID, json.RawMessage(data.Data))
}
