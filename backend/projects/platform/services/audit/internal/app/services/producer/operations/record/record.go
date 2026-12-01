package record

import (
	"context"
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/identity"
	validator "grovehub/services/audit/internal/app/validators/events"
	eventconstants "grovehub/services/audit/internal/app/validators/events/constants"
)

type Publisher interface {
	Produce(context.Context, dto.Event) error
}

type RecordOperation struct {
	publisher Publisher
}

func New(publisher Publisher) *RecordOperation {
	return &RecordOperation{publisher: publisher}
}

func (operation *RecordOperation) Record(ctx context.Context, activity dto.Activity) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(operation.publisher) {
		return validator.ErrInvalidEvent
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != activity.TenantID ||
		utils.IsInvalidUUID(execution.Target.ProjectID) {
		return validator.ErrInvalidEvent
	}

	if activity.AssetVersion > 0 && utils.IsEmpty(activity.OccurrenceID) {
		activity.OccurrenceID = identity.VersionEventID(execution.Target.ProjectID, activity)
	}

	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID:   execution.Target.ProjectID,
		EventID:     activity.OccurrenceID,
		EventType:   events.ActivityOccurred,
		Version:     eventconstants.EnvelopeVersion,
		AggregateID: activity.AssetID,
		OccurredAt:  activity.OccurredAt,
	}, activity)
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return operation.publisher.Produce(ctx, dto.Event{Type: events.ActivityOccurred, Payload: payload})
}
