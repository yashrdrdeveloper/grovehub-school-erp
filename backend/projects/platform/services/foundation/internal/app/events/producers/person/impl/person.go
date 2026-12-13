package impl

import (
	"context"

	"grovehub/libs/platform/scope"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	eventproducers "grovehub/services/foundation/internal/app/events/producers/person"
	eventpipelines "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

type PersonProducer struct {
	operation eventpipelines.Operation
}

var _ eventproducers.ChangedProducer = (*PersonProducer)(nil)

func New(operation eventpipelines.Operation) eventproducers.ChangedProducer {
	return &PersonProducer{operation: operation}
}

func (producer *PersonProducer) Enqueue(ctx context.Context, operation foundationevents.Operation, old, next *persondto.Person) error {
	if producer == nil || producer.operation == nil {
		return scope.ErrDenied
	}
	return producer.operation.Execute(ctx, eventflows.Change{Operation: operation, Old: old, New: next})
}
