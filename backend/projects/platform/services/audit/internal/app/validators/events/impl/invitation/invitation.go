package invitation

import (
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

func Invitation(raw []byte) (coreevents.Envelope[client.InvitationEvent], error) {
	event, err := helpers.DecodeEnvelope[client.InvitationEvent](raw, eventtypes.InvitationDelivery)
	if err != nil {
		return event, err
	}

	data := event.Data
	if data.TenantID == "" || strings.TrimSpace(data.TenantID) != data.TenantID ||
		utils.IsInvalidUUID(data.AccountID) || data.Attempt < 0 ||
		(data.Purpose != "ACCOUNT_SETUP" && data.Purpose != "PASSWORD_RESET" && data.Purpose != "UNKNOWN") {
		return event, events.ErrInvalidEvent
	}

	switch data.Operation {
	case "QUEUED":
		if data.Attempt != 0 || data.Reason != "" || data.NextAttemptAt != nil {
			return event, events.ErrInvalidEvent
		}
	case "CLAIMED", "DELIVERED":
		if data.Attempt < 1 || data.Reason != "" || data.NextAttemptAt != nil {
			return event, events.ErrInvalidEvent
		}
	case "SUPPRESSED":
		if data.Attempt < 1 || data.NextAttemptAt != nil ||
			(data.Reason != "INVALID_PROOF" && data.Reason != "ACCOUNT_INELIGIBLE" && data.Reason != "DELIVERY_UNCERTAIN") {
			return event, events.ErrInvalidEvent
		}
	case "RETRY_SCHEDULED":
		if data.Attempt < 1 || data.Reason != "DELIVERY_FAILED" || data.NextAttemptAt == nil || data.NextAttemptAt.IsZero() {
			return event, events.ErrInvalidEvent
		}
	default:
		return event, events.ErrInvalidEvent
	}

	return event, nil
}
