package impl

import (
	personproducer "grovehub/services/foundation/internal/app/events/producers/person"
	producerimpl "grovehub/services/foundation/internal/app/events/producers/person/impl"
	changedoperation "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/impl"
	changedimpl "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies/impl"
)

// Foundation enqueues atomically but never runs the shared messaging worker.
func (bootstrap *composition) newEvents() personproducer.ChangedProducer {
	store := changedoperation.NewTransactionalStore(bootstrap.events)
	operation := changedoperation.New(changedimpl.New(), store)
	return producerimpl.New(operation)
}
