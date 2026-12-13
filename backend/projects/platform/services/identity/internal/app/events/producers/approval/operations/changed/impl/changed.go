package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval"
	changed "grovehub/services/identity/internal/app/events/producers/approval/operations/changed"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type operation struct {
	events auditproducer.Producer
	mapper approvalmapper.Mapper
}

var _ changed.Operation = (*operation)(nil)

func New(events auditproducer.Producer, mapper approvalmapper.Mapper) changed.Operation {
	return &operation{events: events, mapper: mapper}
}

func (operation *operation) Record(ctx context.Context, action string, before *entity.ApprovalRequest, after entity.ApprovalRequest) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.events) || utils.IsNull(operation.mapper) || !coredatabase.TransactionActive(ctx) {
		return approvalproducer.ErrUnavailable
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID != after.TenantID || after.Version < 1 || after.UpdatedAt.IsZero() {
		return approvalproducer.ErrUnavailable
	}
	if before == nil {
		if action != eventconstants.Created || after.Version != 1 || actor.AccountID != after.RequesterID {
			return approvalproducer.ErrUnavailable
		}
	} else if before.TenantID != after.TenantID || before.RequestID != after.RequestID || after.Version != before.Version+1 {
		return approvalproducer.ErrUnavailable
	}
	data := approvaldto.Changed{
		TenantID: after.TenantID, RequestID: after.RequestID, RequestType: after.RequestType,
		PolicyID: after.PolicyID, RequesterID: after.RequesterID, ActorID: actor.AccountID,
		PayloadSHA256: after.PayloadSHA256, Operation: action, New: operation.mapper.ToSnapshot(after),
	}
	if before != nil {
		old := operation.mapper.ToSnapshot(*before)
		data.Old = &old
	}
	eventID, err := uuid.NewRandom()
	if err != nil {
		return err
	}
	projectID, err := eventscope.TenantProject(ctx, after.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: eventID.String(), EventType: eventconstants.ApprovalChanged,
		Version: 1, AggregateID: after.RequestID, OccurredAt: after.UpdatedAt, CausationID: after.RequestID,
	}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = after.RequestID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return operation.events.Project(ctx, envelope.EventType, payload)
}
