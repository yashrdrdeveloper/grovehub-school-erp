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
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	resource "grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/helpers"
	"grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed"
	"grovehub/services/identity/internal/app/services/security/principal"
)

const EventType = eventconstants.RoleMetadataChanged
const Topic = eventconstants.RoleMetadataChangedTopic

var ErrInvalid = errors.New("invalid role metadata audit transition")

type Recorder struct {
	events auditproducer.Producer
}

func New(events auditproducer.Producer) rolemetadata.Recorder {
	return &Recorder{events: events}
}

func (recorder *Recorder) Record(ctx context.Context, before *resource.Snapshot, after resource.Snapshot) error {
	if recorder.events == nil || !coredatabase.TransactionActive(ctx) || utils.IsEmpty(after.ID) || after.Role == nil || after.Account != nil || utils.IsNotEqual(after.Role.Status, entity.RoleInactive) {
		return ErrInvalid
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	operation, ok := helpers.TransitionOperation(before, after)
	if !ok {
		return ErrInvalid
	}
	at := time.Now().UTC()
	data := changed.Changed{TenantID: actor.TenantID, ActorID: actor.AccountID, ResourceType: eventconstants.AssetRole, Operation: operation, Old: before, New: after}
	projectID, err := eventscope.TenantProject(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: projectID, EventID: uuid.NewString(), EventType: EventType, Version: 1, AggregateID: after.ID, OccurredAt: at}, data)
	if utils.IsEmpty(envelope.CorrelationID) {
		envelope.CorrelationID = envelope.EventID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return recorder.events.Project(ctx, envelope.EventType, payload)
}
