package helpers

import eventconstants "grovehub/services/integration/internal/app/constants/events"

func ValidOperation(action string) bool {
	switch action {
	case eventconstants.ActivityCreated,
		eventconstants.ActivityActivated,
		eventconstants.ActivityDisconnected,
		eventconstants.ActivityTested,
		eventconstants.ActivitySystemMailSenderSetup:
		return true
	default:
		return false
	}
}
