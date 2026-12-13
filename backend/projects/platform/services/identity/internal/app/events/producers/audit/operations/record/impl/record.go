package impl

import (
	"context"

	"grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	infrastructure "grovehub/services/identity/internal/app/accessor/infrastructure"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	identityaudit "grovehub/services/identity/internal/app/events/producers/audit/helpers"
	"grovehub/services/identity/internal/app/events/producers/audit/operations/record"
)

type operation struct{ store infrastructure.EventStore }

var _ record.Operation = (*operation)(nil)

func New(store infrastructure.EventStore) record.Operation { return &operation{store: store} }

func (operation *operation) Execute(ctx context.Context, activity coreevents.AuditActivity) error {
	if operation == nil || utils.IsNull(operation.store) || ctx == nil || ctx.Err() != nil || !database.TransactionActive(ctx) ||
		!identityaudit.ValidateActivity(activity) || activity.OccurredAt.IsZero() {
		return auditproducer.ErrUnavailable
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
	return identityaudit.Enqueue(ctx, operation.store, projectID, activity, activity.OccurrenceID, header.CorrelationID, header.CausationID)
}
