package auditpolicy

import (
	"encoding/json"

	"grovehub/services/audit/client/producer"
)

// ValidateEvent authorizes only Identity-owned typed Audit events.
// Audit separately verifies the envelope, tenant scope and projection schema.
func ValidateEvent(event producer.Event) bool {
	switch event.Type {
	case "identity.account.changed.v1",
		"identity.account.registration.changed.v1",
		"identity.account.metadata.changed.v1",
		"identity.account.authority.changed.v1",
		"identity.role.changed.v1",
		"identity.role.metadata.changed.v1",
		"identity.approval.changed.v1":
		return true
	case producer.InvitationDelivery:
		var envelope struct {
			Data producer.InvitationEvent `json:"data"`
		}
		return json.Unmarshal(event.Payload, &envelope) == nil && validateInvitation(envelope.Data)
	default:
		return false
	}
}

func validateInvitation(data producer.InvitationEvent) bool {
	switch data.Purpose {
	case "ACCOUNT_SETUP", "PASSWORD_RESET", "UNKNOWN":
	default:
		return false
	}

	switch data.Operation {
	case "QUEUED":
		return data.Attempt == 0 && data.Reason == "" && data.NextAttemptAt == nil
	case "CLAIMED", "DELIVERED":
		return data.Attempt >= 1 && data.Reason == "" && data.NextAttemptAt == nil
	case "SUPPRESSED":
		return data.Attempt >= 1 && data.NextAttemptAt == nil &&
			(data.Reason == "INVALID_PROOF" || data.Reason == "ACCOUNT_INELIGIBLE" || data.Reason == "DELIVERY_UNCERTAIN")
	case "RETRY_SCHEDULED":
		return data.Attempt >= 1 && data.Reason == "DELIVERY_FAILED" &&
			data.NextAttemptAt != nil && !data.NextAttemptAt.IsZero()
	default:
		return false
	}
}
