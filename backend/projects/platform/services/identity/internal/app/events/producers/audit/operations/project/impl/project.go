package impl

import (
	"context"
	"encoding/json"

	"grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	infrastructure "grovehub/services/identity/internal/app/accessor/infrastructure"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	identityaudit "grovehub/services/identity/internal/app/events/producers/audit/helpers"
	"grovehub/services/identity/internal/app/events/producers/audit/operations/project"
)

type operation struct{ store infrastructure.EventStore }

var _ project.Operation = (*operation)(nil)

func New(store infrastructure.EventStore) project.Operation { return &operation{store: store} }

func (operation *operation) Execute(ctx context.Context, eventType string, payload []byte) error {
	if operation == nil || utils.IsNull(operation.store) || ctx == nil || ctx.Err() != nil || !database.TransactionActive(ctx) {
		return auditproducer.ErrUnavailable
	}
	activity, ok := identityaudit.ProjectEvent(eventType, payload)
	if !ok || activity.OccurredAt.IsZero() {
		return auditproducer.ErrUnavailable
	}
	var source coreevents.Envelope[json.RawMessage]
	if json.Unmarshal(payload, &source) != nil || source.EventType != eventType || source.Version < 1 {
		return auditproducer.ErrUnavailable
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
	return identityaudit.Enqueue(ctx, operation.store, source.ProjectID, activity, activity.OccurrenceID, source.CorrelationID, source.CausationID)
}
