package helpers

import (
	"grovehub/libs/core/utils"
	"context"
	"time"

	coreevents "grovehub/libs/core/events"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	personevents "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
)

// BuildChanged uses the stable versioned Person Changed event envelope.
func BuildChanged(ctx context.Context, eventID string, operation foundationevents.Operation, old, next *persondto.Person) coreevents.Envelope[personevents.Changed] {
	gid := ""
	if utils.IsNotNull(next) {
		gid = next.GID
	} else if utils.IsNotNull(old) {
		gid = old.GID
	}
	return coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     eventID,
		EventType:   personevents.ChangedType,
		Version:     personevents.ChangedVersion,
		AggregateID: gid,
		OccurredAt:  time.Now().UTC(),
	}, personevents.Changed{Operation: operation, Old: old, New: next})
}
