package impl

import (
	personproducer "grovehub/services/foundation/internal/app/events/producers/person"
	producerimpl "grovehub/services/foundation/internal/app/events/producers/person/impl"
	changed "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	changedimpl "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies/impl"
)

// Foundation enqueues atomically but never runs the shared messaging worker.
func (bootstrap *builder) newEvents() personproducer.ChangedProducer {
	store := changed.NewTransactionalStore(bootstrap.events)
	pipeline := changed.NewChangedPipeline(changedimpl.New(), store)
	return producerimpl.New(pipeline, store)
}
