package impl

import (
	"context"
	"encoding/json"
	"errors"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	client "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	"grovehub/services/audit/internal/app/services/producer"
	"grovehub/services/infrastructure/client/messaging"
)

type Service struct {
	store messaging.EventStore
}

func New(store messaging.EventStore) producer.Service {
	return &Service{store: store}
}

func (service *Service) Produce(ctx context.Context, event client.Event) error {
	if ctx == nil || ctx.Err() != nil || service.store == nil || !coredatabase.TransactionActive(ctx) {
		return errors.New("audit producer requires a transactional outbox")
	}
	topic, known := helpers.Catalog().Topic(event.Type)
	if !known {
		return helpers.ErrInvalidEvent
	}
	entry, err := helpers.Project(ctx, event.Type, event.Payload)
	if err != nil {
		return err
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Tenant || execution.Target.ProjectID != entry.ProjectID || execution.Target.TenantID != entry.TenantID {
		return helpers.ErrInvalidEvent
	}
	var envelope coreevents.Envelope[json.RawMessage]
	if err := json.Unmarshal(event.Payload, &envelope); err != nil {
		return helpers.ErrInvalidEvent
	}
	return service.store.Enqueue(ctx, messaging.Event{EventID: envelope.EventID, Topic: topic, Payload: event.Payload, Metadata: map[string]string{
		"event-id": envelope.EventID, "event-type": envelope.EventType, "project-id": entry.ProjectID, "tenant-id": entry.TenantID, "source": entry.Source, "correlation-id": envelope.CorrelationID, "causation-id": envelope.CausationID,
	}})
}

func (service *Service) Record(ctx context.Context, activity client.Activity) error {
	if ctx == nil || ctx.Err() != nil {
		return helpers.ErrInvalidEvent
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level != scope.Tenant || execution.Target.TenantID != activity.TenantID || utils.ValidateUUID(execution.Target.ProjectID) != nil {
		return helpers.ErrInvalidEvent
	}
	if activity.AssetVersion > 0 && activity.OccurrenceID == "" {
		activity.OccurrenceID = helpers.VersionEventID(execution.Target.ProjectID, activity)
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: execution.Target.ProjectID, EventID: activity.OccurrenceID, EventType: client.ActivityOccurred, Version: 1, AggregateID: activity.AssetID, OccurredAt: activity.OccurredAt}, activity)
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return service.Produce(ctx, client.Event{Type: client.ActivityOccurred, Payload: payload})
}
