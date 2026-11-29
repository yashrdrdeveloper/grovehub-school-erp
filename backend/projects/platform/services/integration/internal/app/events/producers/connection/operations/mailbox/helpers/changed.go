package helpers

import (
	"context"
	"time"

	"github.com/google/uuid"

	coreevents "grovehub/libs/core/events"
	mailboxevents "grovehub/services/integration/internal/app/events/producers/connection/operations/mailbox"
)

func BuildChanged(ctx context.Context, payload mailboxevents.Payload) mailboxevents.Changed {
	return coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     uuid.NewString(),
		EventType:   mailboxevents.ChangedEventType,
		Version:     mailboxevents.ChangedVersion,
		AggregateID: payload.ConnectionID,
		OccurredAt:  time.Now().UTC(),
	}, payload)
}

func ChangedMetadata(event mailboxevents.Changed) map[string]string {
	return map[string]string{
		"event-id":    event.EventID,
		"event-type":  event.EventType,
		"source":      "integration",
		"scope-level": "TENANT",
		"project-id":  event.ProjectID,
		"tenant-id":   event.Data.TenantID,
	}
}
