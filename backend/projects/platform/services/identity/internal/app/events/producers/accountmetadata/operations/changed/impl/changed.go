package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata/helpers"
	changed "grovehub/services/identity/internal/app/events/producers/accountmetadata/operations/changed"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	"grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type operation struct {
	events auditproducer.Producer
	mapper accountmapper.Mapper
}

var _ changed.Operation = (*operation)(nil)

func New(events auditproducer.Producer, mapper accountmapper.Mapper) changed.Operation {
	return &operation{events: events, mapper: mapper}
}

func (operation *operation) Record(ctx context.Context, before entity.Account, after entity.Account) error {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.events) || utils.IsNull(operation.mapper) ||
		!coredatabase.TransactionActive(ctx) || !helpers.ValidTransition(actor.TenantID, before, after) {
		return account.ErrConflict
	}
	projectID, err := eventscope.TenantProject(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	data := accountdto.MetadataChanged{
		TenantID: actor.TenantID, ActorID: actor.AccountID, Operation: eventconstants.Updated,
		Old: operation.mapper.ToMetadataSnapshot(before), New: operation.mapper.ToMetadataSnapshot(after),
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: uuid.NewString(), EventType: eventconstants.AccountMetadataChanged,
		Version: 1, AggregateID: after.AccountID, OccurredAt: after.UpdatedAt,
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
