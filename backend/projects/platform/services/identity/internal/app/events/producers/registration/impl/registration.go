package impl

import (
	"context"

	"grovehub/libs/core/utils"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration"
	"grovehub/services/identity/internal/app/events/producers/registration/operations/changed"
)

type Producer struct{ operation changed.Operation }

var _ registrationproducer.Producer = (*Producer)(nil)

func New(operation changed.Operation) registrationproducer.Producer {
	return &Producer{operation: operation}
}

func (producer *Producer) Enqueue(ctx context.Context, registration registrationproducer.Registration) error {
	if utils.IsNull(producer) || utils.IsNull(producer.operation) {
		return registrationproducer.ErrUnavailable
	}
	return producer.operation.Enqueue(ctx, registration)
}
