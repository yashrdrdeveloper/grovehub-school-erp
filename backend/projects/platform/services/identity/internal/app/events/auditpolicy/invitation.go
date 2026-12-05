package auditpolicy

import (
	"encoding/json"
	"math"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/events/auditpolicy/helpers"
	"grovehub/services/identity/internal/app/events/auditpolicy/internal/dto"
	"grovehub/services/identity/internal/app/events/producers/invitation"
)

func projectInvitation(eventType string, payload []byte) (coreevents.AuditActivity, bool) {
	var event coreevents.Envelope[invitation.Delivery]
	if json.Unmarshal(payload, &event) != nil || utils.IsNotEqual(event.EventType, eventType) ||
		!helpers.ValidateInvitation(event.Data) || utils.IsInvalidUUID(event.Data.AccountID) ||
		int64(event.Data.Attempt) == math.MaxInt64 {
		return coreevents.AuditActivity{}, false
	}
	data := event.Data
	details, err := json.Marshal(dto.InvitationDetails{
		AccountID: data.AccountID, Purpose: data.Purpose, Operation: data.Operation,
		Attempt: data.Attempt, Reason: data.Reason, NextAttemptAt: data.NextAttemptAt,
	})
	if err != nil {
		return coreevents.AuditActivity{}, false
	}
	return coreevents.AuditActivity{
		TenantID: data.TenantID, Source: eventconstants.Source, AssetType: eventconstants.AssetInvitation,
		AssetID: event.AggregateID, Operation: data.Operation, AssetVersion: int64(data.Attempt) + 1,
		SubjectAccountID: data.AccountID, OccurredAt: event.OccurredAt.UTC(), Data: details,
	}, true
}
