package helpers

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"

	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	personevents "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	messagingclient "grovehub/services/infrastructure/client/messaging"
)

// BuildMessage creates the immutable bytes and metadata stored by the outbox.
func BuildMessage(ctx context.Context, change eventflows.Change) (messagingclient.Event, error) {
	if utils.IsNull(ctx) || ctx.Err() != nil {
		return messagingclient.Event{}, scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		(utils.IsNotEqual(execution.Target.Level, scope.Platform) && utils.IsInvalidUUID(execution.Target.ProjectID)) {
		return messagingclient.Event{}, scope.ErrDenied
	}
	eventID := uuid.NewString()
	envelope := BuildChanged(ctx, eventID, change.Operation, change.Old, change.New)
	// A Person is globally stored; this scope describes the authorized mutation,
	// not exclusive ownership of the person record.
	envelope.ProjectID = execution.Target.ProjectID
	metadata := ChangedMetadata(eventID)
	metadata[foundationevents.ScopeLevelMetadata] = string(execution.Target.Level)
	if utils.IsNotEmpty(execution.Target.ProjectID) {
		metadata[foundationevents.ProjectIDMetadata] = execution.Target.ProjectID
	}
	if utils.IsNotEmpty(execution.Target.TenantID) {
		metadata[foundationevents.TenantIDMetadata] = execution.Target.TenantID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return messagingclient.Event{}, err
	}
	return messagingclient.Event{
		EventID:  eventID,
		Topic:    personevents.ChangedTopic,
		Payload:  payload,
		Metadata: metadata,
	}, nil
}
