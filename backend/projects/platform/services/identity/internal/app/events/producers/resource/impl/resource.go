package impl

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	auditclient "grovehub/services/audit/client/producer"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	"grovehub/services/identity/internal/app/events/producers/resource"
	"grovehub/services/identity/internal/app/events/producers/resource/helpers"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/services/security/principal"
)

var ErrInvalid = errors.New("invalid resource audit transition")

type Recorder struct {
	events auditclient.Client
}

var _ resource.Recorder = (*Recorder)(nil)

func New(events auditclient.Client) resource.Recorder {
	return &Recorder{events: events}
}

func (recorder *Recorder) Record(ctx context.Context, request entity.ApprovalRequest, before changed.Snapshot, after changed.Snapshot, at time.Time) error {
	if recorder.events == nil || !coredatabase.TransactionActive(ctx) {
		return ErrInvalid
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(actor.TenantID, request.TenantID) || utils.IsNotEqual(actor.AccountID, request.RequesterID) || utils.IsNotEqual(request.Status, kind.Approved) || utils.IsEmpty(before.ID) || utils.IsNotEqual(before.ID, after.ID) || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || at.IsZero() {
		return ErrInvalid
	}
	resourceType, eventType, _, ok := helpers.EventContract(request.RequestType, before, after)
	if !ok {
		return ErrInvalid
	}
	eventID, err := uuid.NewRandom()
	if err != nil {
		return err
	}
	data := changed.Changed{TenantID: request.TenantID, RequestID: request.RequestID, ActorID: actor.AccountID, ResourceType: resourceType, Operation: request.RequestType, Old: before, New: after}
	projectID, err := eventscope.TenantProject(ctx, request.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: projectID, EventID: eventID.String(), EventType: eventType, Version: 1, AggregateID: after.ID, OccurredAt: at, CausationID: request.RequestID}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = request.RequestID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return recorder.events.Produce(ctx, auditclient.Event{Type: envelope.EventType, Payload: payload})
}
