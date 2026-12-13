package changed

import (
	"context"

	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// Operation coordinates the transactional Person event and its safe audit projection.
type Operation interface {
	Execute(context.Context, eventflows.Change) error
}
