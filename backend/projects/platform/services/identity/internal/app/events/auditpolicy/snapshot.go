package auditpolicy

import (
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/auditpolicy/internal/dto"
)

func optionalID(value string) *string {
	if utils.IsInvalidUUID(value) {
		return nil
	}
	return &value
}

func projectSnapshot(eventType string, payload []byte, assetType string) (coreevents.AuditActivity, bool) {
	var event coreevents.Envelope[dto.Payload]
	if json.Unmarshal(payload, &event) != nil || utils.IsNotEqual(event.EventType, eventType) ||
		event.Data.New == nil || event.Data.New.Version < 1 {
		return coreevents.AuditActivity{}, false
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
		return coreevents.AuditActivity{}, false
	}
	for _, value := range []*dto.Snapshot{data.Old, data.New} {
		if value == nil {
			continue
		}
		if (utils.IsNotEmpty(value.ID) && utils.IsNotEqual(value.ID, event.AggregateID)) ||
			(utils.IsNotEmpty(value.AccountID) && utils.IsNotEqual(value.AccountID, event.AggregateID)) {
			return coreevents.AuditActivity{}, false
		}
		value.TenantID = ""
	}
	if utils.IsEqual(assetType, eventconstants.AssetApproval) && utils.IsNotEqual(data.RequestID, event.AggregateID) {
		return coreevents.AuditActivity{}, false
	}

	details, err := json.Marshal(dto.SnapshotDetails{
		Old: data.Old, New: data.New,
		RequestID: optionalID(data.RequestID), RequestType: data.RequestType,
	})
	if err != nil {
		return coreevents.AuditActivity{}, false
	}

	result := coreevents.AuditActivity{
		TenantID: tenant, Source: eventconstants.Source, AssetType: assetType,
		AssetID: event.AggregateID, Operation: data.Operation, AssetVersion: data.New.Version,
		ActorID: optionalIDString(data.ActorID), PersonID: optionalIDString(data.New.PersonGID),
		OccurredAt: event.OccurredAt.UTC(), Data: details,
	}
	if utils.IsEqual(assetType, eventconstants.AssetAccount) {
		result.SubjectAccountID = event.AggregateID
	}
	return result, true
}

func optionalIDString(value string) string {
	if utils.IsInvalidUUID(value) {
		return ""
	}
	return value
}
