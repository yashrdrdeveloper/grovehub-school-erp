package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workloadkey"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey/strategies"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type KeyRegistrar struct {
	repository repository.KeyRepository
	validator  validator.Validator
}

var _ strategies.RegisterKeyStrategy = (*KeyRegistrar)(nil)

func New(repository repository.KeyRepository, validator validator.Validator) strategies.RegisterKeyStrategy {
	return &KeyRegistrar{repository: repository, validator: validator}
}
func (*KeyRegistrar) Authorize(ctx context.Context, _ *flows.RegisterKey) corepipeline.Outcome[struct{}] {
	if err := access.Require(ctx, capability.KeyRegister); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	return corepipeline.Next[struct{}]()
}
func (strategy *KeyRegistrar) Validate(_ context.Context, state *flows.RegisterKey) corepipeline.Outcome[struct{}] {
	now := time.Now().UTC()
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: state.WorkloadID}}, strategy.validator.GetRules()); err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	input, err := coreannotation.Process(state.Input, strategy.validator.KeyRules(now))
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Input = input
	state.CreatedAt = now
	return corepipeline.Next[struct{}]()
}
func (strategy *KeyRegistrar) Decode(_ context.Context, state *flows.RegisterKey) corepipeline.Outcome[struct{}] {
	publicKey, err := strategy.validator.DecodePublicKey(state.Input)
	if err != nil {
		return corepipeline.Fail[struct{}](err)
	}
	state.Key = entity.WorkloadKey{KeyID: state.Input.KeyID, WorkloadID: state.WorkloadID, PublicKey: publicKey, ValidFrom: state.Input.ValidFrom.UTC(), ValidUntil: state.Input.ValidUntil.UTC(), CreatedAt: state.CreatedAt}
	return corepipeline.Next[struct{}]()
}
func (strategy *KeyRegistrar) Persist(ctx context.Context, state *flows.RegisterKey) corepipeline.Outcome[struct{}] {
	if err := strategy.repository.Create(ctx, state.Key); err != nil {
		return corepipeline.Fail[struct{}](helpers.RepositoryError(err))
	}
	return corepipeline.Return(struct{}{}, false)
}
