package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/identity/internal/app/events/producers/invitation"
)

// ProjectEvent selects Identity-owned schemas and returns only approved fields.
func ProjectEvent(event producer.Event) (producer.Projection, bool) {
	switch event.Type {
	case "identity.account.changed.v1",
		"identity.account.registration.changed.v1",
		"identity.account.metadata.changed.v1",
		"identity.account.authority.changed.v1":
		return projectSnapshot(event, "ACCOUNT")
	case "identity.role.changed.v1", "identity.role.metadata.changed.v1":
		return projectSnapshot(event, "ROLE")
	case "identity.approval.changed.v1":
		return projectSnapshot(event, "APPROVAL")
	case invitation.EventType:
		return projectInvitation(event)
	default:
		return producer.Projection{}, false
	}
}

func validateInvitation(data invitation.Delivery) bool {
	switch data.Purpose {
	case "ACCOUNT_SETUP", "PASSWORD_RESET", "UNKNOWN":
	default:
		return false
	}

	switch data.Operation {
	case "QUEUED":
		return data.Attempt == 0 && utils.IsEmpty(data.Reason) && data.NextAttemptAt == nil
	case "CLAIMED", "DELIVERED":
		return data.Attempt >= 1 && utils.IsEmpty(data.Reason) && data.NextAttemptAt == nil
	case "SUPPRESSED":
		return data.Attempt >= 1 && data.NextAttemptAt == nil &&
			(utils.IsEqual(data.Reason, "INVALID_PROOF") || utils.IsEqual(data.Reason, "ACCOUNT_INELIGIBLE") || utils.IsEqual(data.Reason, "DELIVERY_UNCERTAIN"))
	case "RETRY_SCHEDULED":
		return data.Attempt >= 1 && utils.IsEqual(data.Reason, "DELIVERY_FAILED") &&
			data.NextAttemptAt != nil && !data.NextAttemptAt.IsZero()
	default:
		return false
	}
}
