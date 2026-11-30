package identity

import (
	"strings"

	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/events"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

func Identity(expectedType, assetType string, raw []byte) (coreevents.Envelope[dto.Payload], string, error) {
	event, err := helpers.DecodeEnvelope[dto.Payload](raw, expectedType)
	if err != nil {
		return event, "", err
	}
	if event.Data.New == nil || event.Data.New.Version < 1 {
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
