package helpers

import (
	"context"
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/accessor/infrastructure"
	identityevents "grovehub/services/identity/internal/app/constants/events"
)

func Enqueue(ctx context.Context, store infrastructure.EventStore, projectID string, activity coreevents.AuditActivity, eventID, correlationID, causationID string) error {
	activity.Source = identityevents.Source
	activity.OccurrenceID = eventID
	if len(activity.Data) == 0 {
		activity.Data = json.RawMessage(`{}`)
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: eventID, EventType: coreevents.AuditActivityEventType,
		Version: 1, AggregateID: activity.AssetID, OccurredAt: activity.OccurredAt,
		CorrelationID: correlationID, CausationID: causationID,
	}, activity)
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	metadata := map[string]string{
		coreevents.EventIDMetadata: envelope.EventID, coreevents.EventTypeMetadata: envelope.EventType,
		coreevents.ProjectIDMetadata: projectID, coreevents.TenantIDMetadata: activity.TenantID,
		coreevents.SourceMetadata: identityevents.Source, coreevents.ScopeLevelMetadata: string(scope.Tenant),
	}
	if envelope.CorrelationID != "" {
		metadata[coreevents.CorrelationIDMetadata] = envelope.CorrelationID
	}
	if envelope.CausationID != "" {
		metadata[coreevents.CausationIDMetadata] = envelope.CausationID
	}
	return store.Enqueue(ctx, infrastructure.Event{EventID: eventID, Topic: coreevents.AuditActivityTopic, Payload: payload, Metadata: metadata})
}
