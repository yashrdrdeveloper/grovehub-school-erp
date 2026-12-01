package auditpolicy

import (
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/identity/client/auditpolicy/internal/dto"
)

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}

func projectSnapshot(input producer.Event, assetType string) (producer.Projection, bool) {
	var event coreevents.Envelope[dto.Payload]
	if json.Unmarshal(input.Payload, &event) != nil || event.EventType != input.Type ||
		event.Data.New == nil || event.Data.New.Version < 1 {
		return producer.Projection{}, false
	}

	data := event.Data
	tenant := data.TenantID
	if tenant == "" {
		tenant = data.New.TenantID
	}
	if tenant == "" || strings.TrimSpace(tenant) != tenant ||
		(data.New.TenantID != "" && data.New.TenantID != tenant) ||
		(data.Old != nil && data.Old.TenantID != "" && data.Old.TenantID != tenant) ||
		data.Operation == "" || len(data.Operation) > 80 {
		return producer.Projection{}, false
	}
	for _, value := range []*dto.Snapshot{data.Old, data.New} {
		if value == nil {
			continue
		}
		if (value.ID != "" && value.ID != event.AggregateID) ||
			(value.AccountID != "" && value.AccountID != event.AggregateID) {
			return producer.Projection{}, false
		}
		value.TenantID = ""
	}
	if assetType == "APPROVAL" && data.RequestID != event.AggregateID {
		return producer.Projection{}, false
	}

	details, err := json.Marshal(struct {
		Old         *dto.Snapshot `json:"old"`
		New         *dto.Snapshot `json:"new"`
		RequestID   *string       `json:"requestId,omitempty"`
		RequestType string        `json:"requestType,omitempty"`
	}{
		Old: data.Old, New: data.New,
		RequestID: optionalID(data.RequestID), RequestType: data.RequestType,
	})
	if err != nil {
		return producer.Projection{}, false
	}

	result := producer.Projection{
		TenantID: tenant, Source: Source, AssetType: assetType,
		Operation: data.Operation, AssetVersion: data.New.Version,
		ActorID: optionalID(data.ActorID), PersonID: optionalID(data.New.PersonGID),
		Data: details,
	}
	if assetType == AssetAccount {
		result.SubjectAccountID = optionalID(event.AggregateID)
	}
	return result, true
}
