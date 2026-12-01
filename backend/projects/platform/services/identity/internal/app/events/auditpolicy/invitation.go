package auditpolicy

import (
	"encoding/json"
	"math"
	"time"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/identity/internal/app/events/producers/invitation"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

func projectInvitation(input producer.Event) (producer.Projection, bool) {
	var event coreevents.Envelope[invitation.Delivery]
	if json.Unmarshal(input.Payload, &event) != nil || utils.IsNotEqual(event.EventType, input.Type) ||
		!validateInvitation(event.Data) || utils.IsInvalidUUID(event.Data.AccountID) ||
		int64(event.Data.Attempt) == math.MaxInt64 {
		return producer.Projection{}, false
	}
	data := event.Data
	details, err := json.Marshal(struct {
		AccountID     string     `json:"accountId"`
		Purpose       string     `json:"purpose"`
		Operation     string     `json:"operation"`
		Attempt       int        `json:"attempt"`
		Reason        string     `json:"reason,omitempty"`
		NextAttemptAt *time.Time `json:"nextAttemptAt,omitempty"`
	}{
		AccountID: data.AccountID, Purpose: data.Purpose, Operation: data.Operation,
		Attempt: data.Attempt, Reason: data.Reason, NextAttemptAt: data.NextAttemptAt,
	})
	if err != nil {
		return producer.Projection{}, false
	}
	return producer.Projection{
		TenantID: data.TenantID, Source: eventconstants.Source, AssetType: eventconstants.AssetInvitation,
		Operation: data.Operation, AssetVersion: int64(data.Attempt) + 1,
		SubjectAccountID: &data.AccountID, Data: details,
	}, true
}
