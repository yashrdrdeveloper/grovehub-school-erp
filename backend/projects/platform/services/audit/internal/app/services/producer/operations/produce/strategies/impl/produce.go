package impl

import (
	"context"
	"encoding/json"

	coredatabase "grovehub/libs/core/database"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/projection"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/constants"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/helpers"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/strategies"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
	"grovehub/services/infrastructure/client/messaging"
)

// @Strategy
type Producer struct {
	store  messaging.EventStore
	policy dto.Policy
}

var _ strategies.ProduceStrategy = (*Producer)(nil)

func New(store messaging.EventStore, policy dto.Policy) strategies.ProduceStrategy {
	return &Producer{store: store, policy: policy}
}

func (strategy *Producer) Prepare(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(strategy.store) || !coredatabase.TransactionActive(ctx) {
		return corepipeline.Fail[corepipeline.Empty](constants.ErrTransactionRequired)
	}

	if !validationhelpers.ValidEventType(state.Event.Type) {
		return corepipeline.Fail[corepipeline.Empty](validator.ErrInvalidEvent)
	}
	state.Topic = events.ActivityTopic
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Producer) Project(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	payload, err := helpers.ProjectPayload(state.Event, strategy.policy)
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}

	state.Event.Payload = payload

	entry, err := projection.Project(ctx, state.Event.Type, state.Event.Payload)
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	if entry.Source != strategy.policy.Source {
		return corepipeline.Fail[corepipeline.Empty](validator.ErrInvalidEvent)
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
		return corepipeline.Fail[corepipeline.Empty](validator.ErrInvalidEvent)
	}

	if err := json.Unmarshal(state.Event.Payload, &state.Envelope); err != nil {
		return corepipeline.Fail[corepipeline.Empty](validator.ErrInvalidEvent)
	}
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Producer) Enqueue(ctx context.Context, state *flows.Produce) corepipeline.Outcome[corepipeline.Empty] {
	if err := strategy.store.Enqueue(ctx, helpers.Message(state)); err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	return corepipeline.Return(corepipeline.Empty{}, false)
}
