package impl

import (
	"context"
	"encoding/json"

	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	registrationdto "grovehub/services/identity/internal/app/dto/registration"
	eventscope "grovehub/services/identity/internal/app/events/helpers"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration"
	changed "grovehub/services/identity/internal/app/events/producers/registration/operations/changed"
)

type operation struct{ events auditproducer.Producer }

var _ changed.Operation = (*operation)(nil)

func New(events auditproducer.Producer) changed.Operation { return &operation{events: events} }

func (operation *operation) Enqueue(ctx context.Context, registration registrationproducer.Registration) error {
	if utils.IsNull(operation) || utils.IsNull(operation.events) || !coredatabase.TransactionActive(ctx) {
		return registrationproducer.ErrUnavailable
	}
	data := registrationdto.Changed{
		TenantID: registration.TenantID, ActorID: registration.ActorID, Operation: eventconstants.Created,
		New: registrationdto.Snapshot{AccountID: registration.AccountID, PersonGID: registration.PersonGID, Status: domainconstants.PendingSetup, Version: 1},
	}
	projectID, err := eventscope.TenantProject(ctx, registration.TenantID)
	if err != nil {
		return err
	}
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: projectID, EventID: registration.EventID, EventType: eventconstants.RegistrationChanged,
		Version: 1, AggregateID: registration.AccountID, OccurredAt: registration.At,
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
