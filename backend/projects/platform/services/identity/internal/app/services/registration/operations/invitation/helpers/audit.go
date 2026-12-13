package helpers

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	errorcode "grovehub/services/identity/internal/app/constants/error"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	invitationdto "grovehub/services/identity/internal/app/dto/invitation"
	"grovehub/services/identity/internal/app/entity"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	"grovehub/services/identity/internal/app/services/security/execution"
	executionconstants "grovehub/services/identity/internal/app/services/security/execution/constants"
)

var deliveryNamespace = uuid.MustParse("60b74248-62f8-4de1-928a-dca56dc32dab")

func RecordDelivery(ctx context.Context, audit auditproducer.Producer, tenantID string, entry entity.Invitation, operation, reason string, next *time.Time, at time.Time) error {
	if utils.IsEmpty(tenantID) {
		if utils.IsEqual(operation, eventconstants.Queued) {
			return errors.New(errorcode.InvitationAuditRequiresTenantScopeMessage)
		}
		return nil
	}
	if utils.IsNull(audit) {
		return errors.New(errorcode.InvitationAuditProducerUnavailableMessage)
	}
	verifiedCtx, err := execution.AccountOperation(ctx, &tenantID, executionconstants.InvitationAudit)
	if err != nil {
		return err
	}
	verified, ok := scope.From(verifiedCtx)
	if !ok {
		return scope.ErrDenied
	}
	purpose := entry.Purpose
	if utils.IsNotEqual(purpose, eventconstants.PurposeAccountSetup) && utils.IsNotEqual(purpose, eventconstants.PurposePasswordReset) {
		purpose = eventconstants.PurposeUnknown
	}
	eventID := uuid.NewSHA1(deliveryNamespace, []byte(entry.ID+"/"+strconv.Itoa(entry.Attempts)+"/"+operation)).String()
	data := invitationdto.DeliveryEvent{TenantID: tenantID, AccountID: entry.AccountID, Purpose: purpose, Operation: operation, Attempt: entry.Attempts, Reason: reason, NextAttemptAt: next}
	event := coreevents.NewEnvelope(verifiedCtx, coreevents.Metadata{ProjectID: verified.Target.ProjectID, EventID: eventID, EventType: eventconstants.InvitationDeliveryChanged, Version: 1, AggregateID: entry.ID, OccurredAt: at}, data)
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return audit.Project(verifiedCtx, event.EventType, payload)
}
