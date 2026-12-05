// Package identityevents constructs Identity-owned audit event producers for tests.
package identityevents

import (
	"grovehub/services/identity/internal/app/accessor/infrastructure/impl"
	audit "grovehub/services/identity/internal/app/events/producers/audit"
	auditimpl "grovehub/services/identity/internal/app/events/producers/audit/impl"
	"grovehub/services/infrastructure/client/messaging"
)

func New(store messaging.EventStore) audit.Producer {
	return auditimpl.New(impl.NewEventStore(store))
}
