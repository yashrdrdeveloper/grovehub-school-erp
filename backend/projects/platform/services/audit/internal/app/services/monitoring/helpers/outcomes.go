package helpers

import outcomes "grovehub/services/audit/internal/app/events/consumers/activity/constants"

func NormalizeOutcome(outcome string, err error) string {
	if err != nil {
		return outcomes.Retry
	}

	switch outcome {
	case outcomes.Accepted, outcomes.InvalidEvent, outcomes.IdentityConflict, outcomes.Retry:
		return outcome
	default:
		return outcomes.Retry
	}
}

func BoolValue(value bool) int64 {
	if value {
		return 1
	}

	return 0
}
