package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	approvaldto "grovehub/services/identity/internal/app/dto/approval"
	roledto "grovehub/services/identity/internal/app/dto/role"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/helpers"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed/constants"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type operation struct{ events auditproducer.Producer }

var _ changed.Operation = (*operation)(nil)

func New(events auditproducer.Producer) changed.Operation { return &operation{events: events} }

func (operation *operation) Record(ctx context.Context, before *approvaldto.ResourceSnapshot, after approvaldto.ResourceSnapshot) error {
	if utils.IsNull(operation) || utils.IsNull(operation.events) || !coredatabase.TransactionActive(ctx) ||
		utils.IsEmpty(after.ID) || after.Role == nil || after.Account != nil || utils.IsNotEqual(after.Role.Status, domainconstants.RoleInactive) {
		return constants.ErrInvalid
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	action, ok := helpers.TransitionOperation(before, after)
	if !ok {
		return constants.ErrInvalid
	}
	at := time.Now().UTC()
	data := roledto.MetadataChanged{
		TenantID: actor.TenantID, ActorID: actor.AccountID, ResourceType: eventconstants.AssetRole,
		Operation: action, Old: before, New: after,
	}
	projectID, err := eventscope.TenantProject(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: uuid.NewString(), EventType: eventconstants.RoleMetadataChanged,
		Version: 1, AggregateID: after.ID, OccurredAt: at,
	}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = envelope.EventID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return operation.events.Project(ctx, envelope.EventType, payload)
}
