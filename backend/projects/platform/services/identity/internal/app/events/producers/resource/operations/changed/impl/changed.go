package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	"grovehub/services/identity/internal/app/events/producers/resource/helpers"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed/constants"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type operation struct{ events auditproducer.Producer }

var _ changed.Operation = (*operation)(nil)

func New(events auditproducer.Producer) changed.Operation { return &operation{events: events} }

func (operation *operation) Record(ctx context.Context, request entity.ApprovalRequest, before, after approvaldto.ResourceSnapshot, at time.Time) error {
	if utils.IsNull(operation) || utils.IsNull(operation.events) || !coredatabase.TransactionActive(ctx) {
		return constants.ErrInvalid
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID != request.TenantID || actor.AccountID != request.RequesterID || request.Status != kind.Approved ||
		utils.IsEmpty(before.ID) || before.ID != after.ID || before.Version < 1 || after.Version <= before.Version ||
		after.Version-before.Version != 1 || at.IsZero() {
		return constants.ErrInvalid
	}
	resourceType, eventType, _, ok := helpers.EventContract(request.RequestType, before, after)
	if !ok {
		return constants.ErrInvalid
	}
	eventID, err := uuid.NewRandom()
	if err != nil {
		return err
	}
	data := approvaldto.ResourceChanged{
		TenantID: request.TenantID, RequestID: request.RequestID, ActorID: actor.AccountID,
		ResourceType: resourceType, Operation: request.RequestType, Old: before, New: after,
	}
	projectID, err := eventscope.TenantProject(ctx, request.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: eventID.String(), EventType: eventType, Version: 1,
		AggregateID: after.ID, OccurredAt: at, CausationID: request.RequestID,
	}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = request.RequestID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return operation.events.Project(ctx, envelope.EventType, payload)
}
