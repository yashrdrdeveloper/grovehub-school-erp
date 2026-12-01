package impl

import (
	"grovehub/services/audit"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	"grovehub/services/foundation/internal/app/events/auditpolicy"
	personproducer "grovehub/services/foundation/internal/app/events/producers/person"
	producerimpl "grovehub/services/foundation/internal/app/events/producers/person/impl"
	changed "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	changedimpl "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/strategies/impl"
	"grovehub/services/infrastructure/client/messaging"
)

// Foundation enqueues atomically but never runs the shared messaging worker.
func (bootstrap *builder) newEvents() personproducer.ChangedProducer {
	store := changed.NewTransactionalStore(bootstrap.events)
	domainStore := messaging.BindEventSource(store, foundationevents.Source)
	pipeline := changed.NewChangedPipeline(changedimpl.New(), domainStore)
	return producerimpl.New(pipeline, audit.NewProducer(store, auditpolicy.Policy()))
}
