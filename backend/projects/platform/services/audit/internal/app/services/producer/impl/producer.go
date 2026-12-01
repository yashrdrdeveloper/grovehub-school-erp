package impl

import (
	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/services/producer"
	"grovehub/services/audit/internal/app/services/producer/operations/produce"
	produceimpl "grovehub/services/audit/internal/app/services/producer/operations/produce/strategies/impl"
	"grovehub/services/audit/internal/app/services/producer/operations/record"
	"grovehub/services/infrastructure/client/messaging"
)

// @Service
type Service struct {
	*produce.ProduceOperation
	*record.RecordOperation
}

var _ producer.Service = (*Service)(nil)

func New(store messaging.EventStore, policy dto.Policy) producer.Service {
	// Keep nil stores detectable by Prepare, and bind every real store at
	// the service composition boundary, including non-HTTP callers.
	if utils.IsNotNull(store) {
		store = messaging.BindEventSource(store, policy.Source)
	}
	publication := produce.New(produceimpl.New(store, policy))
	return &Service{
		ProduceOperation: publication,
		RecordOperation:  record.New(publication),
	}
}
