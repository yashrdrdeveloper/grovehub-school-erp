package auditpolicy

import (
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/auditpolicy/internal/dto"
)

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}

func projectSnapshot(input producer.Event, assetType string) (producer.Projection, bool) {
	var event coreevents.Envelope[dto.Payload]
	if json.Unmarshal(input.Payload, &event) != nil || utils.IsNotEqual(event.EventType, input.Type) ||
		event.Data.New == nil || event.Data.New.Version < 1 {
		return producer.Projection{}, false
	}

	data := event.Data
	tenant := data.TenantID
	if utils.IsEmpty(tenant) {
		tenant = data.New.TenantID
	}
	if utils.IsEmpty(tenant) || utils.IsNotEqual(strings.TrimSpace(tenant), tenant) ||
		(utils.IsNotEmpty(data.New.TenantID) && utils.IsNotEqual(data.New.TenantID, tenant)) ||
		(data.Old != nil && utils.IsNotEmpty(data.Old.TenantID) && utils.IsNotEqual(data.Old.TenantID, tenant)) ||
		utils.IsEmpty(data.Operation) || len(data.Operation) > 80 {
		return producer.Projection{}, false
	}
	for _, value := range []*dto.Snapshot{data.Old, data.New} {
		if value == nil {
			continue
		}
		if (utils.IsNotEmpty(value.ID) && utils.IsNotEqual(value.ID, event.AggregateID)) ||
			(utils.IsNotEmpty(value.AccountID) && utils.IsNotEqual(value.AccountID, event.AggregateID)) {
			return producer.Projection{}, false
		}
		value.TenantID = ""
	}
	if utils.IsEqual(assetType, eventconstants.AssetApproval) && utils.IsNotEqual(data.RequestID, event.AggregateID) {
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
		TenantID: tenant, Source: eventconstants.Source, AssetType: assetType,
		Operation: data.Operation, AssetVersion: data.New.Version,
		ActorID: optionalID(data.ActorID), PersonID: optionalID(data.New.PersonGID),
		Data: details,
	}
	if utils.IsEqual(assetType, eventconstants.AssetAccount) {
		result.SubjectAccountID = optionalID(event.AggregateID)
	}
	return result, true
}
