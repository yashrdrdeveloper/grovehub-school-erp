package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	messagingmapper "grovehub/services/infrastructure/internal/app/mappers/messaging"
	messagingrepo "grovehub/services/infrastructure/internal/app/repository/messaging"
	"grovehub/services/infrastructure/internal/app/services/eventstore/helpers"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/flows"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/strategies"
	messagingvalidator "grovehub/services/infrastructure/internal/app/validators/messaging"
	"time"
)

// @Strategy
type Enqueuer struct {
	repository messagingrepo.Repository
	validator  messagingvalidator.Validator
	mapper     messagingmapper.Mapper
}

var _ strategies.EnqueueStrategy = (*Enqueuer)(nil)

func New(repo messagingrepo.Repository, validate messagingvalidator.Validator, mapper messagingmapper.Mapper) strategies.EnqueueStrategy {
	return &Enqueuer{repository: repo, validator: validate, mapper: mapper}
}

func (strategy *Enqueuer) Validate(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(strategy.repository) || utils.IsNull(strategy.validator) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[struct{}](errorcode.ErrInvalidStore)
	}
	validated, err := coreannotation.Process(state.Event, strategy.validator.EventRules())
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Event = validated
	return corepipeline.Next[struct{}]()
}
func (strategy *Enqueuer) Bind(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}] {
	bound, err := helpers.BindExecution(ctx, state.Event)
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Event = bound
	return corepipeline.Next[struct{}]()
}
func (strategy *Enqueuer) Map(_ context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}] {
	entry, err := strategy.mapper.ToEntity(state.Event, time.Now().UTC())
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Entry = entry
	return corepipeline.Next[struct{}]()
}
func (strategy *Enqueuer) Persist(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}] {
	if err := strategy.repository.Enqueue(ctx, state.Entry); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	return corepipeline.Return(struct{}{}, false)
}
