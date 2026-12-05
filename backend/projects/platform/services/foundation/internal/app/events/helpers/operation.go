package helpers

import "grovehub/services/foundation/internal/app/constants/events"

// IsValidOperation reports whether the lifecycle operation belongs to Foundation.
func IsValidOperation(operation events.Operation) bool {
	switch operation {
	case events.Created, events.Updated, events.Deactivated:
		return true
	default:
		return false
	}
}
