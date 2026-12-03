package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	auditclient "grovehub/services/audit/client/producer"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata/helpers"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata/operations/changed"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	mapperimpl "grovehub/services/identity/internal/app/mappers/account/impl"
	"grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/security/principal"
)

const EventType = eventconstants.AccountMetadataChanged
const Topic = eventconstants.AccountMetadataChangedTopic

type Recorder struct {
	events auditclient.Client
	mapper accountmapper.Mapper
}

func New(events auditclient.Client) accountmetadata.Recorder {
	return &Recorder{events: events, mapper: mapperimpl.New()}
}

func (recorder *Recorder) Record(ctx context.Context, before entity.Account, after entity.Account) error {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if recorder.events == nil || !coredatabase.TransactionActive(ctx) || !helpers.ValidTransition(actor.TenantID, before, after) {
		return account.ErrConflict
	}
	data := changed.Changed{TenantID: actor.TenantID, ActorID: actor.AccountID, Operation: eventconstants.Updated, Old: recorder.mapper.ToMetadataSnapshot(before), New: recorder.mapper.ToMetadataSnapshot(after)}
	projectID, err := eventscope.TenantProject(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: projectID, EventID: uuid.NewString(), EventType: EventType, Version: 1, AggregateID: after.AccountID, OccurredAt: after.UpdatedAt}, data)
	if envelope.CorrelationID == "" {
		envelope.CorrelationID = envelope.EventID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return recorder.events.Produce(ctx, auditclient.Event{Type: envelope.EventType, Payload: payload})
}
