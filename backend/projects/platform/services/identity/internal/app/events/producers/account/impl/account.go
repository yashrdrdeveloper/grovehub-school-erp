package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	infrastructure "grovehub/services/identity/internal/app/accessor/infrastructure"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	producer "grovehub/services/identity/internal/app/events/producers/account"
	"grovehub/services/identity/internal/app/events/producers/account/helpers"
	changed "grovehub/services/identity/internal/app/events/producers/account/operations/changed"
	"grovehub/services/identity/internal/app/mappers/account"
	mapperimpl "grovehub/services/identity/internal/app/mappers/account/impl"
)

type Producer struct {
	events infrastructure.EventStore
	mapper account.Mapper
}

var _ producer.ChangedProducer = (*Producer)(nil)

func New(events infrastructure.EventStore) producer.ChangedProducer {
	return &Producer{events: events, mapper: mapperimpl.New()}
}

func (publisher *Producer) Enqueue(ctx context.Context, operation string, old *entity.Account, next *entity.Account) error {
	if ctx == nil || ctx.Err() != nil || publisher.events == nil {
		return scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		(execution.Target.Level != scope.Platform && utils.IsInvalidUUID(execution.Target.ProjectID)) {
		return scope.ErrDenied
	}
	if !helpers.MatchesTarget(execution.Target, old, next) {
		return scope.ErrDenied
	}
	eventID := uuid.NewString()
	accountID := ""
	if next != nil {
		accountID = next.AccountID
	} else if old != nil {
		accountID = old.AccountID
	}

	envelope := coreevents.NewEnvelope(ctx, coreevents.Metadata{
		ProjectID:   execution.Target.ProjectID,
		EventID:     eventID,
		EventType:   eventconstants.AccountChanged,
		Version:     1,
		AggregateID: accountID,
		OccurredAt:  time.Now().UTC(),
	}, changed.Changed{
		Operation: operation,
		Old:       publisher.snapshot(old),
		New:       publisher.snapshot(next),
	})
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	metadata := map[string]string{
		eventconstants.MetadataEventID:    eventID,
		eventconstants.MetadataEventType:  eventconstants.AccountChanged,
		eventconstants.MetadataSource:     eventconstants.Source,
		eventconstants.MetadataScopeLevel: string(execution.Target.Level),
	}
	if utils.IsNotEmpty(execution.Target.ProjectID) {
		metadata[eventconstants.MetadataProjectID] = execution.Target.ProjectID
	}
	if utils.IsNotEmpty(execution.Target.TenantID) {
		metadata[eventconstants.MetadataTenantID] = execution.Target.TenantID
	}
	return publisher.events.Enqueue(ctx, infrastructure.Event{
		EventID:  eventID,
		Topic:    eventconstants.AccountChangedTopic,
		Payload:  payload,
		Metadata: metadata,
	})
}

func (publisher *Producer) snapshot(value *entity.Account) *changed.Snapshot {
	if value == nil {
		return nil
	}
	snapshot := publisher.mapper.ToSnapshot(*value)
	return &snapshot
}
