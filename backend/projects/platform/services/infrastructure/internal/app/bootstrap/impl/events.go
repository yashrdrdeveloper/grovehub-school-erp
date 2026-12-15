package impl

import (
	client "grovehub/services/infrastructure/client/messaging"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	dispatch "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch"
	dispatchimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch/impl"
)

// Events owns the dispatcher lifecycle, not the HTTP client or publisher.
func (b *composition) newEvents(store repository.Repository, publisher client.Publisher) dispatch.Operation {
	return dispatchimpl.NewDispatcher(store, publisher, b.logger)
}
