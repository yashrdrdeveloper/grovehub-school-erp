package impl

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	integrationevents "grovehub/services/integration/internal/app/constants/events"
	"grovehub/services/integration/internal/app/entity"
	activity "grovehub/services/integration/internal/app/events/producers/connection/operations/activity"
	activityhelpers "grovehub/services/integration/internal/app/events/producers/connection/operations/activity/helpers"
)

type operation struct{ events infrastructure.EventStore }

var _ activity.Operation = (*operation)(nil)

func New(events infrastructure.EventStore) activity.Operation { return &operation{events: events} }

func (operation *operation) Record(ctx context.Context, entry entity.Connection, action string, at time.Time) error {
	if utils.IsNull(operation) || utils.IsNull(operation.events) || !coredatabase.TransactionActive(ctx) {
		return errorconstants.ErrIntegrationEventStoreRequired
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil || utils.IsInvalidUUID(entry.TenantID) || utils.IsInvalidUUID(entry.ID) || utils.IsInvalidUUID(entry.OwnerGID) || !activityhelpers.ValidOperation(action) {
		return scope.ErrDenied
	}
	if execution.Target.Level == scope.Tenant {
		if execution.Target.TenantID != entry.TenantID || utils.IsInvalidUUID(execution.Target.ProjectID) {
			return scope.ErrDenied
		}
	} else if execution.Target.Level != scope.Project || action != integrationevents.ActivityActivated || execution.Capability != authorizationconstants.OAuthCallbackCapability || execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID || utils.IsInvalidUUID(execution.Target.ProjectID) {
		return scope.ErrDenied
	}

	actorID := ""
	if actor, verified := session.PrincipalFrom(ctx); verified && actor.TenantID == entry.TenantID && actor.ProjectID == execution.Target.ProjectID && !utils.IsInvalidUUID(actor.AccountID) {
		actorID = actor.AccountID
	}
	activityData := coreevents.AuditActivity{
		TenantID: entry.TenantID, Source: integrationevents.Source, AssetType: integrationevents.AssetConnection, AssetID: entry.ID,
		ActorID: actorID, PersonID: entry.OwnerGID, Operation: action, OccurredAt: at.UTC(), Data: json.RawMessage(`{}`),
	}
	activityData.OccurrenceID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(strings.Join([]string{
		entry.TenantID, execution.Target.ProjectID, entry.ID, action, activityData.OccurredAt.Format(time.RFC3339Nano),
	}, ":"))).String()
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		EventID: activityData.OccurrenceID, EventType: coreevents.AuditActivityEventType, Version: 1,
		AggregateID: entry.ID, OccurredAt: activityData.OccurredAt,
	}, activityData)
	envelope.ProjectID = execution.Target.ProjectID
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	metadata := map[string]string{
		coreevents.EventIDMetadata: envelope.EventID, coreevents.EventTypeMetadata: envelope.EventType,
		coreevents.ProjectIDMetadata: envelope.ProjectID, coreevents.TenantIDMetadata: activityData.TenantID,
		coreevents.SourceMetadata: activityData.Source, coreevents.ScopeLevelMetadata: string(scope.Tenant),
	}
	if envelope.CorrelationID != "" {
		metadata[coreevents.CorrelationIDMetadata] = envelope.CorrelationID
	}
	if envelope.CausationID != "" {
		metadata[coreevents.CausationIDMetadata] = envelope.CausationID
	}
	return operation.events.Enqueue(ctx, infrastructure.Event{EventID: envelope.EventID, Topic: coreevents.AuditActivityTopic, Payload: payload, Metadata: metadata})
}
