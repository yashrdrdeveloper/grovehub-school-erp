package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	coredatabase "grovehub/libs/core/database"
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	infrastructure "grovehub/services/identity/internal/app/accessor/infrastructure"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/account/helpers"
	changed "grovehub/services/identity/internal/app/events/producers/account/operations/changed"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
)

type operation struct {
	events infrastructure.EventStore
	mapper accountmapper.Mapper
}

var _ changed.Operation = (*operation)(nil)

func New(events infrastructure.EventStore, mapper accountmapper.Mapper) changed.Operation {
	return &operation{events: events, mapper: mapper}
}

func (operation *operation) Enqueue(ctx context.Context, action string, old, next *entity.Account) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(operation) || utils.IsNull(operation.events) || utils.IsNull(operation.mapper) {
		return scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		(execution.Target.Level != scope.Platform && utils.IsInvalidUUID(execution.Target.ProjectID)) ||
		!helpers.MatchesTarget(execution.Target, old, next) {
		return scope.ErrDenied
	}
	if !coredatabase.TransactionActive(ctx) {
		return errorconstants.ErrAccountEventTransactionRequired
	}
	accountID := ""
	if next != nil {
		accountID = next.AccountID
	} else if old != nil {
		accountID = old.AccountID
	}
	eventID := uuid.NewString()
	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID: execution.Target.ProjectID, EventID: eventID, EventType: eventconstants.AccountChanged,
		Version: 1, AggregateID: accountID, OccurredAt: time.Now().UTC(),
	}, accountdto.Changed{Operation: action, Old: operation.snapshot(old), New: operation.snapshot(next)})
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	metadata := map[string]string{
		eventconstants.MetadataEventID: eventID, eventconstants.MetadataEventType: eventconstants.AccountChanged,
		eventconstants.MetadataSource: eventconstants.Source, eventconstants.MetadataScopeLevel: string(execution.Target.Level),
	}
	if utils.IsNotEmpty(execution.Target.ProjectID) {
		metadata[eventconstants.MetadataProjectID] = execution.Target.ProjectID
	}
	if utils.IsNotEmpty(execution.Target.TenantID) {
		metadata[eventconstants.MetadataTenantID] = execution.Target.TenantID
	}
	if utils.IsNotEmpty(envelope.CorrelationID) {
		metadata[coreevents.CorrelationIDMetadata] = envelope.CorrelationID
	}
	if utils.IsNotEmpty(envelope.CausationID) {
		metadata[coreevents.CausationIDMetadata] = envelope.CausationID
	}
	return operation.events.Enqueue(ctx, infrastructure.Event{
		EventID: eventID, Topic: eventconstants.AccountChangedTopic, Payload: payload, Metadata: metadata,
	})
}

func (operation *operation) snapshot(value *entity.Account) *accountdto.Snapshot {
	if utils.IsNull(value) {
		return nil
	}
	snapshot := operation.mapper.ToSnapshot(*value)
	return &snapshot
}
