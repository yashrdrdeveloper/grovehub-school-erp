package impl

import (
	"context"
	"time"

	coreevents "grovehub/libs/core/events"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	"grovehub/services/identity/internal/app/events/producers/authentication"
	"grovehub/services/identity/internal/app/services/security/execution"
	executionconstants "grovehub/services/identity/internal/app/services/security/execution/constants"
)

type Recorder struct {
	events auditproducer.Producer
}

var _ authentication.Recorder = (*Recorder)(nil)

func New(events auditproducer.Producer) authentication.Recorder {
	return &Recorder{events: events}
}

func (recorder *Recorder) Record(ctx context.Context, tenantID string, accountID string, operation string) error {
	return recorder.record(ctx, tenantID, accountID, accountID, operation, executionconstants.AuthenticationAudit)
}

func (recorder *Recorder) RecordRejectedLogin(ctx context.Context, tenantID string, accountID string) error {
	return recorder.record(ctx, tenantID, accountID, "", eventconstants.LoginFailed, executionconstants.RejectedLogin)
}

func (recorder *Recorder) record(ctx context.Context, tenantID string, accountID string, actorID string, operation string, capability string) error {
	if utils.IsNull(recorder.events) {
		return authentication.ErrUnavailable
	}

	executionContext, err := execution.AccountOperation(ctx, &tenantID, capability)
	if err != nil {
		return err
	}

	return recorder.events.Record(executionContext, coreevents.AuditActivity{
		OccurrenceID: uuid.NewString(),
		TenantID:     tenantID,
		Source:       eventconstants.Source,
		AssetType:    eventconstants.AssetAccount,
		AssetID:      accountID,
		ActorID:      actorID,
		Operation:    operation,
		OccurredAt:   time.Now().UTC(),
	})
}
