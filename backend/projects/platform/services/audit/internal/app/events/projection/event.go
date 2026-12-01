package projection

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

var eventValidator = validatorimpl.New()

// ValidEventType checks syntax, not a business-specific registration list.
// Typed events must additionally match the owning service's source namespace.
func ValidEventType(kind string) bool {
	return validationhelpers.ValidEventType(kind)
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
	if utils.IsNull(ctx) {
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
