package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/entity"
	producer "grovehub/services/identity/internal/app/events/producers/account"
	changed "grovehub/services/identity/internal/app/events/producers/account/operations/changed"
	infrastructure "grovehub/services/infrastructure/client/messaging"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
)

type Producer struct {
	events infrastructure.EventStore
}

var _ producer.ChangedProducer = (*Producer)(nil)

func New(events infrastructure.EventStore) producer.ChangedProducer {
	return &Producer{events: events}
}

func snapshot(account *entity.Account) *changed.Snapshot {
	if account == nil {
		return nil
	}
	tenantID := ""
	if account.TenantID != nil {
		tenantID = *account.TenantID
	}
	return &changed.Snapshot{
		AccountID: account.AccountID,
		PersonGID: account.PersonGID,
		TenantID:  tenantID,
		Username:  account.Username,
		Status:    string(account.Status),
		Version:   account.Version,
	}
}

func (publisher *Producer) Enqueue(ctx context.Context, operation string, old *entity.Account, next *entity.Account) error {
	if ctx == nil || ctx.Err() != nil || publisher.events == nil {
		return scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		(execution.Target.Level != scope.Platform && utils.ValidateUUID(execution.Target.ProjectID) != nil) {
		return scope.ErrDenied
	}
	if !matchesTarget(execution.Target, old, next) {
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
		Old:       snapshot(old),
		New:       snapshot(next),
	})
	payload, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	metadata := map[string]string{
		eventconstants.MetadataEventID: eventID,
		eventconstants.MetadataEventType: eventconstants.AccountChanged,
		eventconstants.MetadataSource: eventconstants.Source,
		eventconstants.MetadataScopeLevel: string(execution.Target.Level),
	}
	if utils.IsNotEmpty(execution.Target.ProjectID) {
		metadata[eventconstants.MetadataProjectID] = execution.Target.ProjectID
	}
	if utils.IsNotEmpty(execution.Target.TenantID) {
		metadata[eventconstants.MetadataTenantID] = execution.Target.TenantID
	}
	return publisher.events.Enqueue(ctx, infrastructure.Event{
		EventID: eventID,
		Topic:   eventconstants.AccountChangedTopic,
		Payload: payload,
		Metadata: metadata,
	})
}

// matchesTarget checks every snapshot, including the old owner on updates.
// A tenantless account is platform-owned; the schema has no project owner
// column that could establish a project-only account.
func matchesTarget(target scope.Target, old, next *entity.Account) bool {
	if old == nil && next == nil {
		return false
	}
	if old != nil && next != nil && utils.IsNotEqual(old.AccountID, next.AccountID) {
		return false
	}
	for _, account := range []*entity.Account{old, next} {
		if account == nil {
			continue
		}
		if utils.IsEmpty(account.AccountID) {
			return false
		}
		if account.TenantID == nil {
			if target.Level != scope.Platform {
				return false
			}
		} else if target.Level != scope.Tenant || utils.IsNotEqual(*account.TenantID, target.TenantID) {
			return false
		}
	}
	return true
}
