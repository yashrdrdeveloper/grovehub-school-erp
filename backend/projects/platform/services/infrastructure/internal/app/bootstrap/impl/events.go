package impl

import (
	client "grovehub/services/infrastructure/client/messaging"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	dispatch "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch"
)

// Events owns the dispatcher lifecycle, not the HTTP client or publisher.
func (b *builder) newEvents(store repository.Repository, publisher client.Publisher) *dispatch.Dispatcher {
	return dispatch.NewDispatcher(store, publisher, b.logger)
}
