package helpers

import (
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	invitationdto "grovehub/services/identity/internal/app/dto/invitation"
)

func ValidateInvitation(data invitationdto.DeliveryEvent) bool {
	switch data.Purpose {
	case eventconstants.PurposeAccountSetup, eventconstants.PurposePasswordReset, eventconstants.PurposeUnknown:
	default:
		return false
	}

	switch data.Operation {
	case eventconstants.Queued:
		return data.Attempt == 0 && utils.IsEmpty(data.Reason) && data.NextAttemptAt == nil
	case eventconstants.Claimed, eventconstants.Delivered:
		return data.Attempt >= 1 && utils.IsEmpty(data.Reason) && data.NextAttemptAt == nil
	case eventconstants.Suppressed:
		return data.Attempt >= 1 && data.NextAttemptAt == nil &&
			(utils.IsEqual(data.Reason, eventconstants.ReasonInvalidProof) || utils.IsEqual(data.Reason, eventconstants.ReasonAccountIneligible) || utils.IsEqual(data.Reason, eventconstants.ReasonDeliveryUncertain))
	case eventconstants.RetryScheduled:
		return data.Attempt >= 1 && utils.IsEqual(data.Reason, eventconstants.ReasonDeliveryFailed) &&
			data.NextAttemptAt != nil && !data.NextAttemptAt.IsZero()
	default:
		return false
	}
}
