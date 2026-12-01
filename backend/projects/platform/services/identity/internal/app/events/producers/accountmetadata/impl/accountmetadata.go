package impl

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/google/uuid"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditclient "grovehub/services/audit/client/producer"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata/operations/changed"
	"grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/security/principal"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

const EventType = eventconstants.AccountMetadataChanged
const Topic = eventconstants.AccountMetadataChangedTopic

type Recorder struct {
	events auditclient.Client
}

func New(events auditclient.Client) accountmetadata.Recorder {
	return &Recorder{events: events}
}

func (recorder *Recorder) Record(ctx context.Context, before entity.Account, after entity.Account) error {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if recorder.events == nil || !coredatabase.TransactionActive(ctx) || before.TenantID == nil || after.TenantID == nil || *before.TenantID != actor.TenantID || *after.TenantID != actor.TenantID || before.AccountID == "" || before.AccountID != after.AccountID || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || after.UpdatedAt.IsZero() || after.Username == nil || reflect.DeepEqual(before.Username, after.Username) {
		return account.ErrConflict
	}
	// Metadata changes must not change the projected identity or authority.
	expected := before
	expected.Username = after.Username
	expected.Version = after.Version
	expected.UpdatedAt = after.UpdatedAt
	expected.SearchDetails = after.SearchDetails
	if !reflect.DeepEqual(expected, after) {
		return account.ErrConflict
	}
	data := changed.Changed{TenantID: actor.TenantID, ActorID: actor.AccountID, Operation: eventconstants.Updated, Old: changed.Snapshot{AccountID: before.AccountID, Username: before.Username, Version: before.Version}, New: changed.Snapshot{AccountID: after.AccountID, Username: after.Username, Version: after.Version}}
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
