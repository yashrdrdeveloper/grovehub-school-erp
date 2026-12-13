package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/entity"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	"grovehub/services/identity/internal/app/events/producers/account/operations/changed"
)

type Producer struct{ operation changed.Operation }

var _ accountproducer.ChangedProducer = (*Producer)(nil)

func New(operation changed.Operation) accountproducer.ChangedProducer {
	return &Producer{operation: operation}
}

func (producer *Producer) Enqueue(ctx context.Context, action string, old, next *entity.Account) error {
	if utils.IsNull(producer) || utils.IsNull(producer.operation) {
		return scope.ErrDenied
	}
	return producer.operation.Enqueue(ctx, action, old, next)
}
