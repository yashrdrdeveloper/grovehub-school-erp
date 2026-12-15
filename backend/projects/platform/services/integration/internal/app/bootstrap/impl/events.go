package impl

import (
	producer "grovehub/services/integration/internal/app/events/producers/connection"
	producerimpl "grovehub/services/integration/internal/app/events/producers/connection/impl"
	activityimpl "grovehub/services/integration/internal/app/events/producers/connection/operations/activity/impl"
	mailboximpl "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox/impl"
	changedimpl "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox/strategies/impl"
)

// newEvents follows Foundation's event-producer composition pattern.
func (b *composition) newEvents() producer.Producer {
	operation := mailboximpl.New(changedimpl.New(), b.publisher)
	return producerimpl.New(operation, activityimpl.New(b.eventStore))
}
