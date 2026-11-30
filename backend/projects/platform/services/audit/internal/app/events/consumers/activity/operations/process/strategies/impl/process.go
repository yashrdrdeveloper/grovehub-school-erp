package impl

import (
	"context"
	"errors"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/audit/internal/app/events/consumers/activity/constants"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/flows"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/strategies"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/rejection"
)

// @Strategy
type Processor struct {
	repository activity.Repository
	rejected   rejection.Repository
}

var _ strategies.ProcessStrategy = (*Processor)(nil)

func New(repository activity.Repository, rejected rejection.Repository) strategies.ProcessStrategy {
	return &Processor{repository: repository, rejected: rejected}
}

func (strategy *Processor) Project(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	entry, err := helpers.Project(ctx, state.EventType, state.Message.Payload)
	if errors.Is(err, helpers.ErrInvalidEvent) {
		return strategy.reject(ctx, state, constants.InvalidEvent, constants.InvalidEventReason, err)
	}
	if err != nil {
		return corepipeline.Fail[string](err)
	}
	state.Entry = entry
	return corepipeline.Next[string]()
}

func (strategy *Processor) VerifyDelivery(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	// A payload cannot establish its own tenant ownership.
	if !helpers.MatchesDelivery(state.Entry, state.Message.Metadata) {
		return strategy.reject(ctx, state, constants.InvalidEvent, constants.InvalidEventReason, helpers.ErrInvalidEvent)
	}
	return corepipeline.Next[string]()
}

func (strategy *Processor) Persist(ctx context.Context, state *flows.Process) corepipeline.Outcome[string] {
	err := strategy.repository.Insert(ctx, state.Entry)
	if errors.Is(err, activity.ErrConflict) {
		return strategy.reject(ctx, state, constants.IdentityConflict, constants.IdentityConflictReason, err)
	}

	// Preserve the existing monitoring outcome even when storage returns a retryable error.
	state.Outcome = constants.Accepted
	if err != nil {
		return corepipeline.Fail[string](err)
	}
	return corepipeline.Return(state.Outcome, false)
}

func (strategy *Processor) reject(ctx context.Context, state *flows.Process, outcome, reason string, original error) corepipeline.Outcome[string] {
	state.Outcome = outcome
	if strategy.rejected == nil {
		return corepipeline.Fail[string](original)
	}
	if err := strategy.rejected.Record(ctx, state.EventType, state.Message.Payload, reason); err != nil {
		return corepipeline.Fail[string](err)
	}
	return corepipeline.Return(outcome, false)
}
