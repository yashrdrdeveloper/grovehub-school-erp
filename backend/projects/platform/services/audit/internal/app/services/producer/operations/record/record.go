package record

import (
	"context"
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	client "grovehub/services/audit/client/producer"
	eventhelpers "grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	eventconstants "grovehub/services/audit/internal/app/validators/events/constants"
)

type Publisher interface {
	Produce(context.Context, client.Event) error
}

type RecordOperation struct {
	publisher Publisher
}

func New(publisher Publisher) *RecordOperation {
	return &RecordOperation{publisher: publisher}
}

func (operation *RecordOperation) Record(ctx context.Context, activity client.Activity) error {
	if ctx == nil || ctx.Err() != nil {
		return eventhelpers.ErrInvalidEvent
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != activity.TenantID ||
		utils.IsInvalidUUID(execution.Target.ProjectID) {
		return eventhelpers.ErrInvalidEvent
	}

	if activity.AssetVersion > 0 && activity.OccurrenceID == "" {
		activity.OccurrenceID = eventhelpers.VersionEventID(execution.Target.ProjectID, activity)
	}

	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID:   execution.Target.ProjectID,
		EventID:     activity.OccurrenceID,
		EventType:   client.ActivityOccurred,
		Version:     eventconstants.EnvelopeVersion,
		AggregateID: activity.AssetID,
		OccurredAt:  activity.OccurredAt,
	}, activity)
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return operation.publisher.Produce(ctx, client.Event{Type: client.ActivityOccurred, Payload: payload})
}
