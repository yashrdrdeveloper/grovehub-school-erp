package helpers

import (
	"context"
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
)

// BuildAuditMessage emits a safe generic projection for a verified tenant-user
// mutation; it excludes Person names and contact details.
func BuildAuditMessage(ctx context.Context, execution scope.Execution, change eventflows.Change) (infrastructure.Event, error) {
	if ctx == nil || ctx.Err() != nil || scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Tenant || utils.IsInvalidUUID(execution.Target.ProjectID) ||
		utils.IsInvalidUUID(execution.Target.TenantID) || utils.IsInvalidUUID(execution.PrincipalID) ||
		utils.IsNull(change.New) {
		return infrastructure.Event{}, scope.ErrDenied
	}

	activity := coreevents.AuditActivity{
		TenantID:     execution.Target.TenantID,
		Source:       foundationevents.Source,
		AssetType:    foundationevents.AssetPerson,
		AssetID:      change.New.GID,
		PersonID:     change.New.GID,
		ActorID:      execution.PrincipalID,
		AssetVersion: change.New.Version,
		Operation:    string(change.Operation),
		OccurredAt:   change.New.UpdatedAt.UTC(),
		Data:         json.RawMessage(`{}`),
	}
	activity.OccurrenceID = coreevents.VersionedAuditEventID(execution.Target.ProjectID, activity)
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     activity.OccurrenceID,
		EventType:   coreevents.AuditActivityEventType,
		Version:     1,
		AggregateID: activity.AssetID,
		OccurredAt:  activity.OccurredAt,
	}, activity)
	envelope.ProjectID = execution.Target.ProjectID
	payload, err := json.Marshal(envelope)
	if err != nil {
		return infrastructure.Event{}, err
	}
	metadata := map[string]string{
		coreevents.EventIDMetadata:    envelope.EventID,
		coreevents.EventTypeMetadata:  envelope.EventType,
		coreevents.ProjectIDMetadata:  envelope.ProjectID,
		coreevents.TenantIDMetadata:   activity.TenantID,
		coreevents.SourceMetadata:     activity.Source,
		coreevents.ScopeLevelMetadata: string(scope.Tenant),
	}
	if envelope.CorrelationID != "" {
		metadata[coreevents.CorrelationIDMetadata] = envelope.CorrelationID
	}
	if envelope.CausationID != "" {
		metadata[coreevents.CausationIDMetadata] = envelope.CausationID
	}
	return infrastructure.Event{EventID: envelope.EventID, Topic: coreevents.AuditActivityTopic, Payload: payload, Metadata: metadata}, nil
}
