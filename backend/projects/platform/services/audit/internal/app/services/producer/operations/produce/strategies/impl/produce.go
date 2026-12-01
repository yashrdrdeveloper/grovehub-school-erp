package impl

import (
	"context"
	"encoding/json"

	coredatabase "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	client "grovehub/services/audit/client/producer"
	eventhelpers "grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/constants"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/helpers"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/strategies"
	"grovehub/services/infrastructure/client/messaging"
)

// @Strategy
type Producer struct {
	store  messaging.EventStore
	policy client.Policy
}

var _ strategies.ProduceStrategy = (*Producer)(nil)

func New(store messaging.EventStore, policy client.Policy) strategies.ProduceStrategy {
	return &Producer{store: store, policy: policy}
}

func (strategy *Producer) Prepare(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	if ctx == nil || ctx.Err() != nil || strategy.store == nil || !coredatabase.TransactionActive(ctx) {
		return corepipeline.Fail[corepipeline.Empty](constants.ErrTransactionRequired)
	}

	topic, known := eventhelpers.Catalog().Topic(state.Event.Type)
	if !known {
		return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
	}
	state.Topic = topic
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Producer) Project(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	entry, err := eventhelpers.Project(ctx, state.Event.Type, state.Event.Payload)
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	// A caller cannot select another service's source through its payload.
	if strategy.policy.Source == "" || entry.Source != strategy.policy.Source {
		return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
	}
	if state.Event.Type == client.ActivityOccurred {
		var envelope struct {
			Data client.Activity `json:"data"`
		}
		if strategy.policy.ValidateActivity == nil || json.Unmarshal(state.Event.Payload, &envelope) != nil || !strategy.policy.ValidateActivity(envelope.Data) {
			return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
		}
	} else if strategy.policy.ValidateEvent == nil || !strategy.policy.ValidateEvent(state.Event) {
		return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
	}
	state.Entry = entry
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Producer) Authorize(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Tenant ||
		execution.Target.ProjectID != state.Entry.ProjectID ||
		execution.Target.TenantID != state.Entry.TenantID {
		return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
	}

	if err := json.Unmarshal(state.Event.Payload, &state.Envelope); err != nil {
		return corepipeline.Fail[corepipeline.Empty](eventhelpers.ErrInvalidEvent)
	}
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Producer) Enqueue(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	if err := strategy.store.Enqueue(ctx, helpers.Message(state)); err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	return corepipeline.Return(corepipeline.Empty{}, false)
}
