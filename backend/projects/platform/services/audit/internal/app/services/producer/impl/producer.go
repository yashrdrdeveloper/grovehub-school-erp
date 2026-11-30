package impl

import (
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

func New(store messaging.EventStore) producer.Service {
	publication := produce.New(produceimpl.New(store))
	return &Service{
		ProduceOperation: publication,
		RecordOperation:  record.New(publication),
	}
}
