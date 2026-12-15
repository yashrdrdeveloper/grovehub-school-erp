package impl

import (
	producer "grovehub/services/identity/internal/app/events/producers/account"
	producerimpl "grovehub/services/identity/internal/app/events/producers/account/impl"
	changedimpl "grovehub/services/identity/internal/app/events/producers/account/operations/changed/impl"
	accountmapper "grovehub/services/identity/internal/app/mappers/account/impl"
)

func (b *composition) newEvents() producer.ChangedProducer {
	return producerimpl.New(changedimpl.New(b.events, accountmapper.New()))
}
