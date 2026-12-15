package impl

import (
	client "grovehub/services/infrastructure/client/messaging"
	mapperimpl "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	eventstoreimpl "grovehub/services/infrastructure/internal/app/services/eventstore/impl"
	validatorimpl "grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

func (b *composition) newStore(repository repository.Repository) client.EventStore {
	return eventstoreimpl.New(repository, validatorimpl.New(), mapperimpl.New())
}
