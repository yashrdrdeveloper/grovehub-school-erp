package helpers

import (
	"context"
	"time"

	"github.com/google/uuid"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/platform/scope"
	integrationevents "grovehub/services/integration/internal/app/constants/events"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

func BuildChanged(ctx context.Context, payload connectiondto.MailboxChanged) connectiondto.MailboxChangedEnvelope {
	return coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     uuid.NewString(),
		EventType:   connectiondto.ChangedEventType,
		Version:     connectiondto.MailboxChangedVersion,
		AggregateID: payload.ConnectionID,
		OccurredAt:  time.Now().UTC(),
	}, payload)
}

func ChangedMetadata(event connectiondto.MailboxChangedEnvelope) map[string]string {
	metadata := map[string]string{
		coreevents.EventIDMetadata:    event.EventID,
		coreevents.EventTypeMetadata:  event.EventType,
		coreevents.SourceMetadata:     integrationevents.Source,
		coreevents.ScopeLevelMetadata: string(scope.Tenant),
		coreevents.ProjectIDMetadata:  event.ProjectID,
		coreevents.TenantIDMetadata:   event.Data.TenantID,
	}
	if event.CorrelationID != "" {
		metadata[coreevents.CorrelationIDMetadata] = event.CorrelationID
	}
	if event.CausationID != "" {
		metadata[coreevents.CausationIDMetadata] = event.CausationID
	}
	return metadata
}
