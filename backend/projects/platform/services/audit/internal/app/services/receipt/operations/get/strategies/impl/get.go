package impl

import (
	"context"
	"errors"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt/helpers"
	"grovehub/services/audit/internal/app/services/receipt/operations/get/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/get/strategies"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Strategy
type Reader struct {
	repository repository.Repository
	validator  validator.ReceiptValidator
	mapper     mapper.ReceiptMapper
}

var _ strategies.GetStrategy = (*Reader)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) strategies.GetStrategy {
	return &Reader{repository: repo, validator: rules, mapper: mapping}
}

func (strategy *Reader) Authorize(ctx context.Context, state *flows.Get) corepipeline.Outcome[dto.Response] {
	if _, err := helpers.Authorize(ctx, state.Target, capability.ReceiptRead); err != nil {
		return corepipeline.Fail[dto.Response](err)
	}
	if utils.IsNull(strategy.repository) || utils.IsNull(strategy.validator) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[dto.Response](coreerrors.NewError(definitions.ReceiptUnavailable))
	}

	return corepipeline.Next[dto.Response]()
}

func (strategy *Reader) Prepare(_ context.Context, state *flows.Get) corepipeline.Outcome[dto.Response] {
	validated, err := coreannotation.Process(dto.GetParams{ExecutionID: state.ExecutionID}, strategy.validator.GetRules())
	if err != nil {
		return corepipeline.Fail[dto.Response](err)
	}
	state.ExecutionID = validated.ExecutionID
	return corepipeline.Next[dto.Response]()
}

func (strategy *Reader) Query(ctx context.Context, state *flows.Get) corepipeline.Outcome[dto.Response] {
	value, err := strategy.repository.Get(ctx, state.Target, state.ExecutionID)
	if errors.Is(err, repository.ErrNotFound) {
		return corepipeline.Fail[dto.Response](coreerrors.NewError(definitions.ReceiptNotFound))
	}
	if err != nil {
		return corepipeline.Fail[dto.Response](coreerrors.Wrap(definitions.ReceiptUnavailable, err))
	}
	if value.ProjectID != state.Target.ProjectID || value.TenantID != state.Target.TenantID || value.ExecutionID != state.ExecutionID {
		return corepipeline.Fail[dto.Response](coreerrors.NewError(definitions.ReceiptDenied))
	}
	state.Value = value
	return corepipeline.Next[dto.Response]()
}

func (strategy *Reader) MapResponse(_ context.Context, state *flows.Get) corepipeline.Outcome[dto.Response] {
	return corepipeline.Return(strategy.mapper.ToResponse(state.Value), false)
}
