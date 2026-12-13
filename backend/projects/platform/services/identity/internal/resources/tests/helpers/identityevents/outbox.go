// Package identityevents constructs Identity-owned audit event producers for tests.
package identityevents

import (
	"grovehub/services/identity/internal/app/accessor/infrastructure/impl"
	audit "grovehub/services/identity/internal/app/events/producers/audit"
	auditimpl "grovehub/services/identity/internal/app/events/producers/audit/impl"
	projectimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/project/impl"
	recordimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/record/impl"
	"grovehub/services/infrastructure/client/messaging"
)

func New(store messaging.EventStore) audit.Producer {
	eventStore := impl.NewEventStore(store)
	return auditimpl.New(recordimpl.New(eventStore), projectimpl.New(eventStore))
}
