package helpers

import (
	"context"
	"grovehub/libs/core/utils"
	"time"

	coreevents "grovehub/libs/core/events"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

// BuildChanged uses the stable versioned Person Changed event envelope.
func BuildChanged(ctx context.Context, eventID string, operation foundationevents.Operation, old, next *persondto.Person) coreevents.Envelope[persondto.Changed] {
	gid := ""
	if utils.IsNotNull(next) {
		gid = next.GID
	} else if utils.IsNotNull(old) {
		gid = old.GID
	}
	return coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     eventID,
		EventType:   persondto.ChangedType,
		Version:     persondto.ChangedVersion,
		AggregateID: gid,
		OccurredAt:  time.Now().UTC(),
	}, persondto.Changed{Operation: operation, Old: old, New: next})
}
