package identity

import (
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/events"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/constants"
)

func Identity(expectedType, assetType string, raw []byte) (coreevents.Envelope[dto.Payload], string, error) {
	var event coreevents.Envelope[dto.Payload]
	if len(raw) > constants.MaxPayloadBytes || json.Unmarshal(raw, &event) != nil ||
		event.EventType != expectedType || event.Version != constants.EnvelopeVersion ||
		utils.IsInvalidUUID(event.ProjectID) || utils.IsInvalidUUID(event.EventID) || utils.IsInvalidUUID(event.AggregateID) ||
		event.OccurredAt.IsZero() || event.Data.New == nil || event.Data.New.Version < 1 {
		return event, "", events.ErrInvalidEvent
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
		return event, "", events.ErrInvalidEvent
	}

	for _, value := range []*dto.Snapshot{data.Old, data.New} {
		if value == nil {
			continue
		}
		if (value.ID != "" && value.ID != event.AggregateID) ||
			(value.AccountID != "" && value.AccountID != event.AggregateID) {
			return event, "", events.ErrInvalidEvent
		}
	}

	if assetType == "APPROVAL" && data.RequestID != event.AggregateID {
		return event, "", events.ErrInvalidEvent
	}

	return event, tenant, nil
}
