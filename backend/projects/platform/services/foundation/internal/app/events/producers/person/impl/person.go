package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	eventproducers "grovehub/services/foundation/internal/app/events/producers/person"
	eventpipelines "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	eventhelpers "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/helpers"
)

type PersonProducer struct {
	pipeline eventpipelines.Pipeline
	events   infrastructure.EventStore
}

var _ eventproducers.ChangedProducer = (*PersonProducer)(nil)

// New requires the service-local pipeline and Infrastructure outbox store.
func New(pipeline eventpipelines.Pipeline, store infrastructure.EventStore) eventproducers.ChangedProducer {
	return &PersonProducer{pipeline: pipeline, events: store}
}

func (producer *PersonProducer) Enqueue(ctx context.Context, operation foundationevents.Operation, old, next *persondto.Person) error {
	change := eventflows.Change{Operation: operation, Old: old, New: next}
	if !eventhelpers.HasChanged(change) {
		return nil
	}
	if utils.IsNull(ctx) || utils.IsNull(producer.pipeline) {
		return scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil {
		return scope.ErrDenied
	}

	// Only verified tenant user execution can produce an account-attributed Audit
	// occurrence. Platform, project and non-user executions never invent an actor.
	auditRequired := utils.IsEqual(execution.Target.Level, scope.Tenant) && utils.IsEqual(execution.PrincipalType, scope.User)
	if auditRequired && utils.IsNull(producer.events) {
		return scope.ErrDenied
	}
	if err := producer.pipeline.Enqueue(ctx, change); err != nil {
		return err
	}
	if !auditRequired {
		return nil
	}

	auditEvent, err := eventhelpers.BuildAuditMessage(ctx, execution, change)
	if err != nil {
		return err
	}
	return producer.events.Enqueue(ctx, auditEvent)
}
