package impl

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	integrationevents "grovehub/services/integration/internal/app/constants/events"
	"grovehub/services/integration/internal/app/entity"
)

var errEventStoreRequired = errors.New("integration event store is required")

func (r *ConnectionRepository) recordActivity(ctx context.Context, entry entity.Connection, operation string, at time.Time) error {
	if r == nil || utils.IsNull(r.events) || !coredatabase.TransactionActive(ctx) {
		return errEventStoreRequired
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Tenant || execution.Target.TenantID != entry.TenantID ||
		utils.IsInvalidUUID(execution.Target.ProjectID) || utils.IsInvalidUUID(entry.TenantID) ||
		utils.IsInvalidUUID(entry.ID) || utils.IsInvalidUUID(entry.OwnerGID) || !validActivityOperation(operation) {
		return scope.ErrDenied
	}

	actorID := ""
	if actor, verified := session.PrincipalFrom(ctx); verified && actor.TenantID == entry.TenantID && actor.ProjectID == execution.Target.ProjectID && !utils.IsInvalidUUID(actor.AccountID) {
		actorID = actor.AccountID
	}
	activity := coreevents.AuditActivity{
		TenantID:   entry.TenantID,
		Source:     integrationevents.Source,
		AssetType:  "CONNECTION",
		AssetID:    entry.ID,
		ActorID:    actorID,
		PersonID:   entry.OwnerGID,
		Operation:  operation,
		OccurredAt: at.UTC(),
		Data:       json.RawMessage(`{}`),
	}
	activity.OccurrenceID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(strings.Join([]string{
		entry.TenantID, execution.Target.ProjectID, entry.ID, operation, activity.OccurredAt.Format(time.RFC3339Nano),
	}, ":"))).String()
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID:     activity.OccurrenceID,
		EventType:   coreevents.AuditActivityEventType,
		Version:     1,
		AggregateID: entry.ID,
		OccurredAt:  activity.OccurredAt,
	}, activity)
	envelope.ProjectID = execution.Target.ProjectID
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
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
	return r.events.Enqueue(ctx, infrastructure.Event{
		EventID: envelope.EventID, Topic: coreevents.AuditActivityTopic, Payload: payload, Metadata: metadata,
	})
}

func validActivityOperation(operation string) bool {
	switch operation {
	case "CREATED", "ACTIVATED", "DISCONNECTED", "TESTED", "SYSTEM_MAIL_SENDER_CONFIGURED":
		return true
	default:
		return false
	}
}
