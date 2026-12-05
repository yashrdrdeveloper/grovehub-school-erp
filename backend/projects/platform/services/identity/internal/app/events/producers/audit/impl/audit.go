package impl

import (
	"context"
	"encoding/json"
	"errors"

	"grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	infrastructure "grovehub/services/identity/internal/app/accessor/infrastructure"
	identityevents "grovehub/services/identity/internal/app/constants/events"
	identityaudit "grovehub/services/identity/internal/app/events/auditpolicy"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
)

var errUnavailable = errors.New("Identity event outbox unavailable")

type producer struct{ store infrastructure.EventStore }

var _ auditproducer.Producer = (*producer)(nil)

func New(store infrastructure.EventStore) auditproducer.Producer { return &producer{store: store} }

func (p *producer) Record(ctx context.Context, activity coreevents.AuditActivity) error {
	if p == nil || utils.IsNull(p.store) || ctx == nil || ctx.Err() != nil || !database.TransactionActive(ctx) ||
		!identityaudit.ValidateActivity(activity) || activity.OccurredAt.IsZero() {
		return errUnavailable
	}
	projectID, err := eventscope.TenantProject(ctx, activity.TenantID)
	if err != nil {
		return err
	}
	if utils.IsEmpty(activity.SubjectAccountID) {
		activity.SubjectAccountID = identityaudit.SubjectAccount(activity)
	}
	header := coreevents.NewEnvelope(ctx, coreevents.Metadata{}, activity)
	activity.OccurrenceID = coreevents.OccurrenceAuditEventID(projectID, activity, header.CorrelationID)
	return p.enqueue(ctx, projectID, activity, activity.OccurrenceID, header.CorrelationID, header.CausationID)
}

func (p *producer) Project(ctx context.Context, eventType string, payload []byte) error {
	if p == nil || utils.IsNull(p.store) || ctx == nil || ctx.Err() != nil || !database.TransactionActive(ctx) {
		return errUnavailable
	}
	activity, ok := identityaudit.ProjectEvent(eventType, payload)
	if !ok || activity.OccurredAt.IsZero() {
		return errUnavailable
	}
	var source coreevents.Envelope[json.RawMessage]
	if json.Unmarshal(payload, &source) != nil || source.EventType != eventType || source.Version < 1 {
		return errUnavailable
	}
	execution, verified := scope.From(ctx)
	if !verified || scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != activity.TenantID || execution.Target.ProjectID != source.ProjectID {
		return scope.ErrDenied
	}
	if activity.AssetVersion > 0 {
		activity.OccurrenceID = coreevents.VersionedAuditEventID(source.ProjectID, activity)
	} else {
		activity.OccurrenceID = coreevents.OccurrenceAuditEventID(source.ProjectID, activity, source.CorrelationID)
	}
	return p.enqueue(ctx, source.ProjectID, activity, activity.OccurrenceID, source.CorrelationID, source.CausationID)
}

func (p *producer) enqueue(ctx context.Context, projectID string, activity coreevents.AuditActivity, eventID, correlationID, causationID string) error {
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
	data, err := json.Marshal(envelope)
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
	return p.store.Enqueue(ctx, infrastructure.Event{EventID: eventID, Topic: coreevents.AuditActivityTopic, Payload: data, Metadata: metadata})
}
