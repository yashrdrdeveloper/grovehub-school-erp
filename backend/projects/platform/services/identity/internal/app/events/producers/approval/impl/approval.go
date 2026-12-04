package impl

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	auditclient "grovehub/services/audit/client/producer"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	producer "grovehub/services/identity/internal/app/events/producers/approval"
	"grovehub/services/identity/internal/app/events/producers/approval/operations/changed"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	mapperimpl "grovehub/services/identity/internal/app/mappers/approval/impl"
	"grovehub/services/identity/internal/app/services/security/principal"
)

const EventType = eventconstants.ApprovalChanged
const Topic = eventconstants.ApprovalChangedTopic

var ErrUnavailable = producer.ErrUnavailable

type Recorder struct {
	events auditclient.Client
	mapper approvalmapper.Mapper
}

var _ producer.Recorder = (*Recorder)(nil)

func New(events auditclient.Client) producer.Recorder {
	return &Recorder{events: events, mapper: mapperimpl.New()}
}

func (recorder *Recorder) Record(ctx context.Context, operation string, before *entity.ApprovalRequest, after entity.ApprovalRequest) error {
	if utils.IsNull(ctx) || utils.IsNull(recorder) || utils.IsNull(recorder.events) || !coredatabase.TransactionActive(ctx) {
		return ErrUnavailable
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(actor.TenantID, after.TenantID) || after.Version < 1 || after.UpdatedAt.IsZero() {
		return ErrUnavailable
	}
	if before == nil {
		if operation != eventconstants.Created || after.Version != 1 || utils.IsNotEqual(actor.AccountID, after.RequesterID) {
			return ErrUnavailable
		}
	} else if utils.IsNotEqual(before.TenantID, after.TenantID) || utils.IsNotEqual(before.RequestID, after.RequestID) || after.Version != before.Version+1 {
		return ErrUnavailable
	}
	data := changed.Changed{TenantID: after.TenantID, RequestID: after.RequestID, RequestType: after.RequestType, PolicyID: after.PolicyID, RequesterID: after.RequesterID, ActorID: actor.AccountID, PayloadSHA256: after.PayloadSHA256, Operation: operation, New: recorder.mapper.ToSnapshot(after)}
	if before != nil {
		old := recorder.mapper.ToSnapshot(*before)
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
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: projectID, EventID: eventID.String(), EventType: EventType, Version: 1, AggregateID: after.RequestID, OccurredAt: after.UpdatedAt, CausationID: after.RequestID}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = after.RequestID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return recorder.events.Produce(ctx, auditclient.Event{Type: envelope.EventType, Payload: payload})
}
