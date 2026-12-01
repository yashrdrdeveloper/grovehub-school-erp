package helpers

import (
	"context"
	"regexp"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

var eventValidator = validatorimpl.New()

var eventTypePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_]*)+\.v[1-9][0-9]*$`)

// ValidEventType checks syntax, not a business-specific registration list.
// Typed events must additionally match the owning service's source namespace.
func ValidEventType(kind string) bool {
	return len(kind) <= 128 && eventTypePattern.MatchString(kind)
}

// DeliveryType selects the canonical metadata value. An invalid value is
// replaced by a bounded diagnostic token so rejected records never store
// arbitrary header content.
func DeliveryType(metadata map[string]string) string {
	kind := metadata[events.EventTypeMetadata]
	if !ValidEventType(kind) {
		return events.InvalidEventType
	}
	return kind
}

func Project(ctx context.Context, kind string, raw []byte) (entity.Activity, error) {
	if ctx == nil {
		return entity.Activity{}, ErrInvalidEvent
	}
	if err := ctx.Err(); err != nil {
		return entity.Activity{}, err
	}
	if !ValidEventType(kind) {
		return entity.Activity{}, ErrInvalidEvent
	}
	if kind == events.ActivityOccurred {
		return projectOccurrence(raw)
	}
	return projectVersioned(kind, raw)
}
