package impl

import (
	"context"
	"encoding/json"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditclient "grovehub/services/audit/client/producer"
	"grovehub/services/identity/internal/app/entity"
	producer "grovehub/services/identity/internal/app/events/producers/registration"
	repo "grovehub/services/identity/internal/app/repository/account"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

const EventType = eventconstants.RegistrationChanged
const Topic = eventconstants.RegistrationChangedTopic

type Snapshot struct {
	AccountID string               `json:"accountId"`
	PersonGID string               `json:"personGid"`
	Status    entity.AccountStatus `json:"status"`
	Version   int64                `json:"version"`
}

type Changed struct {
	TenantID  string    `json:"tenantId"`
	ActorID   string    `json:"actorId"`
	Operation string    `json:"operation"`
	Old       *Snapshot `json:"old"`
	New       Snapshot  `json:"new"`
}

type Producer struct {
	store auditclient.Client
}

func New(store auditclient.Client) producer.Producer {
	return &Producer{store: store}
}

func (producer *Producer) Enqueue(ctx context.Context, registration repo.Registration) error {
	if producer.store == nil || !coredatabase.TransactionActive(ctx) {
		return repo.ErrConflict
	}
	data := Changed{TenantID: registration.TenantID, ActorID: registration.ActorID, Operation: eventconstants.Created, New: Snapshot{AccountID: registration.AccountID, PersonGID: registration.PersonGID, Status: entity.PendingSetup, Version: 1}}
	projectID, err := eventscope.TenantProject(ctx, registration.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{ProjectID: projectID, EventID: registration.EventID, EventType: EventType, Version: 1, AggregateID: registration.AccountID, OccurredAt: registration.At}, data)
	if envelope.CorrelationID == "" {
		envelope.CorrelationID = envelope.EventID
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	return producer.store.Produce(ctx, auditclient.Event{Type: envelope.EventType, Payload: payload})
}
