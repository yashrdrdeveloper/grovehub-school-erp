package helpers

import (
	"context"
	"encoding/json"

	dto "grovehub/services/audit/internal/app/dto/events"
	"grovehub/services/audit/internal/app/entity"
)

func projectIdentity(_ context.Context, expectedType, assetType string, raw []byte) (entity.Activity, error) {
	event, tenant, err := eventValidator.Identity(expectedType, assetType, raw)
	if err != nil {
		return entity.Activity{}, err
	}

	data := event.Data
	for _, value := range []*dto.Snapshot{data.Old, data.New} {
		if value != nil {
			value.TenantID = ""
		}
	}

	projected, err := json.Marshal(struct {
		Old         *dto.Snapshot `json:"old"`
		New         *dto.Snapshot `json:"new"`
		RequestID   *string       `json:"requestId,omitempty"`
		RequestType string        `json:"requestType,omitempty"`
	}{
		Old: data.Old,
		New: data.New,
		RequestID: optionalID(data.RequestID),
		RequestType: data.RequestType,
	})
	if err != nil {
		return entity.Activity{}, ErrInvalidEvent
	}

	entry := entity.Activity{
		ProjectID:     event.ProjectID,
		SourceEventID: event.EventID,
		TenantID:      tenant,
		AssetType:     assetType,
		AssetID:       event.AggregateID,
		AuditType:     expectedType,
		Operation:     data.Operation,
		Source:        "identity",
		AssetVersion:  data.New.Version,
		ActorID:       optionalID(data.ActorID),
		PersonID:      optionalID(data.New.PersonGID),
		Data:          projected,
		OccurredAt:    event.OccurredAt.UTC(),
	}

	return finalizeProjection(entry, versionedKey(entry), entry.ActorID, json.RawMessage(projected))
}
