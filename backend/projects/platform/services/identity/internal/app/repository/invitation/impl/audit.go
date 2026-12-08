package impl

import (
	"context"
	"encoding/json"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"strconv"
	"time"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"

	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/invitation"
	queries "grovehub/services/identity/internal/app/repository/invitation/constants"
	"grovehub/services/identity/internal/app/services/security/execution"
	executionconstants "grovehub/services/identity/internal/app/services/security/execution/constants"
)

var deliveryNamespace = uuid.MustParse("60b74248-62f8-4de1-928a-dca56dc32dab")

func (repository *Repository) record(ctx context.Context, entry entity.Invitation, operation string, reason string, next *time.Time, at time.Time) error {
	var owner struct{ TenantID *string }
	if err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.AuditOwner, entry.AccountID).Scan(&owner).Error; err != nil {
		return err
	}
	// A legacy orphan or tenantless record has no safe tenant visibility.
	// Do not block suppression of an obsolete job or assign a fabricated tenant.
	if utils.IsNull(owner.TenantID) || utils.IsEmpty(*owner.TenantID) {
		if utils.IsEqual(operation, eventconstants.Queued) {
			return errors.New(errorconstants.InvitationAuditRequiresTenantScopeMessage)
		}
		return nil
	}
	if utils.IsNull(repository.audit) {
		return errors.New(errorconstants.InvitationAuditProducerUnavailableMessage)
	}
	ctx, err := execution.AccountOperation(ctx, owner.TenantID, executionconstants.InvitationAudit)
	if err != nil {
		return err
	}
	verified, ok := scope.From(ctx)
	if !ok {
		return scope.ErrDenied
	}
	purpose := entry.Purpose
	if utils.IsNotEqual(purpose, eventconstants.PurposeAccountSetup) && utils.IsNotEqual(purpose, eventconstants.PurposePasswordReset) {
		purpose = eventconstants.PurposeUnknown
	}
	eventID := uuid.NewSHA1(deliveryNamespace, []byte(entry.ID+"/"+strconv.Itoa(entry.Attempts)+"/"+operation)).String()
	data := invitation.Delivery{TenantID: *owner.TenantID, AccountID: entry.AccountID, Purpose: purpose, Operation: operation, Attempt: entry.Attempts, Reason: reason, NextAttemptAt: next}
	event := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: verified.Target.ProjectID, EventID: eventID, EventType: invitation.EventType, Version: 1, AggregateID: entry.ID, OccurredAt: at}, data)
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return repository.audit.Project(ctx, event.EventType, payload)
}
