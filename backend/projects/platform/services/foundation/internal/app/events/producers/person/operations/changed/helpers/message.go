package helpers

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"

	personevents "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	eventflows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	messagingclient "grovehub/services/infrastructure/client/messaging"
)

// BuildMessage creates the immutable bytes and metadata stored by the outbox.
func BuildMessage(ctx context.Context, change eventflows.Change) (messagingclient.Event, error) {
	if ctx == nil || ctx.Err() != nil {
		return messagingclient.Event{}, scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		(execution.Target.Level != scope.Platform && utils.ValidateUUID(execution.Target.ProjectID) != nil) {
		return messagingclient.Event{}, scope.ErrDenied
	}
	eventID := uuid.NewString()
	envelope := BuildChanged(ctx, eventID, change.Operation, change.Old, change.New)
	// A Person is globally stored; this scope describes the authorized mutation,
	// not exclusive ownership of the person record.
	envelope.ProjectID = execution.Target.ProjectID
	metadata := ChangedMetadata(eventID)
	metadata["scope-level"] = string(execution.Target.Level)
	if execution.Target.ProjectID != "" {
		metadata["project-id"] = execution.Target.ProjectID
	}
	if execution.Target.TenantID != "" {
		metadata["tenant-id"] = execution.Target.TenantID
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
