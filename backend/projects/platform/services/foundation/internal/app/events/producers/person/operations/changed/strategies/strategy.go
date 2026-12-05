package strategies

import (
	"context"

	infrastructure "grovehub/services/foundation/internal/app/accessor/infrastructure"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// @Strategy
type ChangedStrategy interface {
	ShouldEmit(eventflows.Change) bool
	Build(context.Context, eventflows.Change) (infrastructure.Event, error)
}
