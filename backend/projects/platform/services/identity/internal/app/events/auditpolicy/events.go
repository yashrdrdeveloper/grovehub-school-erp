package auditpolicy

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/client/producer"
	"grovehub/services/identity/internal/app/events/producers/invitation"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

// projectEvent selects Identity-owned schemas and returns only approved fields.
func projectEvent(event producer.Event) (producer.Projection, bool) {
	switch event.Type {
	case eventconstants.AccountChanged,
		eventconstants.RegistrationChanged,
		eventconstants.AccountMetadataChanged,
		eventconstants.AccountAuthorityChanged:
		return projectSnapshot(event, eventconstants.AssetAccount)
	case eventconstants.RoleChanged, eventconstants.RoleMetadataChanged:
		return projectSnapshot(event, eventconstants.AssetRole)
	case eventconstants.ApprovalChanged:
		return projectSnapshot(event, eventconstants.AssetApproval)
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
