package projection

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
	validatorimpl "grovehub/services/audit/internal/app/validators/events/impl"
)

var eventValidator = validatorimpl.New()

// DeliveryType selects the canonical metadata value. An invalid value is
// replaced by a bounded diagnostic token so rejected records never store
// arbitrary header content.
func DeliveryType(metadata map[string]string) string {
	kind := metadata[events.EventTypeMetadata]
	if !validationhelpers.ValidEventType(kind) {
		return events.InvalidEventType
	}
	return kind
}

func Project(ctx context.Context, kind string, raw []byte) (entity.Activity, error) {
	if utils.IsNull(ctx) {
		return entity.Activity{}, validator.ErrInvalidEvent
	}
	if err := ctx.Err(); err != nil {
		return entity.Activity{}, err
	}
	if !validationhelpers.ValidEventType(kind) {
		return entity.Activity{}, validator.ErrInvalidEvent
	}
	if kind == events.ActivityOccurred {
		return projectOccurrence(raw)
	}
	return projectVersioned(kind, raw)
}
