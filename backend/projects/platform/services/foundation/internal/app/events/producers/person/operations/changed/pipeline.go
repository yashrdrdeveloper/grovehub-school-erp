// Package pipelines executes Person change event rules inside the business transaction.
package changed

import (
	"context"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	infrastructure "grovehub/services/foundation/internal/app/accessor/infrastructure"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	changedstrategies "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies"
)

// Pipeline is the narrow producer-facing event operation.
type Pipeline interface {
	Enqueue(context.Context, eventflows.Change) error
}

type ChangedPipeline struct {
	strategy changedstrategies.ChangedStrategy
	store    infrastructure.EventStore
}

var _ Pipeline = (*ChangedPipeline)(nil)

func NewChangedPipeline(strategy changedstrategies.ChangedStrategy, store infrastructure.EventStore) *ChangedPipeline {
	return &ChangedPipeline{strategy: strategy, store: store}
}

func (pipeline *ChangedPipeline) Rules() coreevents.Rules[eventflows.Change, infrastructure.Event] {
	return coreevents.Rules[eventflows.Change, infrastructure.Event]{
		ShouldEmit: pipeline.strategy.ShouldEmit,
		Build:      pipeline.strategy.Build,
		Enqueue:    pipeline.store.Enqueue,
	}
}

func (pipeline *ChangedPipeline) Enqueue(ctx context.Context, change eventflows.Change) error {
	if utils.IsNull(pipeline) || utils.IsNull(pipeline.strategy) || utils.IsNull(pipeline.store) {
		return coreevents.ErrIncompleteRules
	}
	return coreevents.Run(ctx, change, pipeline.Rules())
}
