package impl

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditclient "grovehub/services/audit/client/producer"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/resource"
	"grovehub/services/identity/internal/app/events/producers/resource/operations/changed"
	"grovehub/services/identity/internal/app/services/security/principal"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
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
	if actor.TenantID != request.TenantID || actor.AccountID != request.RequesterID || request.Status != kind.Approved || before.ID == "" || before.ID != after.ID || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || at.IsZero() {
		return ErrInvalid
	}
	resourceType, eventType, _, err := eventContract(request.RequestType, before, after)
	if err != nil {
		return err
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
	if envelope.CorrelationID == "" {
		envelope.CorrelationID = request.RequestID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return recorder.events.Produce(ctx, auditclient.Event{Type: envelope.EventType, Payload: payload})
}

func eventContract(operation kind.RequestType, before changed.Snapshot, after changed.Snapshot) (string, string, string, error) {
	switch operation {
	case kind.RoleLifecycleChange, kind.RolePermissionChange:
		if before.Role != nil && after.Role != nil && before.Account == nil && after.Account == nil {
			return eventconstants.AssetRole, eventconstants.RoleChanged, eventconstants.RoleChangedTopic, nil
		}
	case kind.RoleAssignmentChange, kind.AccountLifecycleChange:
		if before.Account != nil && after.Account != nil && before.Role == nil && after.Role == nil {
			return eventconstants.AssetAccount, eventconstants.AccountAuthorityChanged, eventconstants.AccountAuthorityChangedTopic, nil
		}
	}
	return "", "", "", ErrInvalid
}
