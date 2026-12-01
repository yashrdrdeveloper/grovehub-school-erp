package record

import (
	"context"
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	validator "grovehub/services/audit/internal/app/validators/events"
	eventconstants "grovehub/services/audit/internal/app/validators/events/constants"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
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
	if ctx == nil || ctx.Err() != nil {
		return validator.ErrInvalidEvent
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != activity.TenantID ||
		utils.IsInvalidUUID(execution.Target.ProjectID) {
		return validator.ErrInvalidEvent
	}

	if activity.AssetVersion > 0 && activity.OccurrenceID == "" {
		activity.OccurrenceID = validationhelpers.VersionEventID(execution.Target.ProjectID, activity)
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
