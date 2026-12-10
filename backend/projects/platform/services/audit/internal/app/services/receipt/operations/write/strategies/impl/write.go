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
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt/helpers"
	"grovehub/services/audit/internal/app/services/receipt/operations/write/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/write/strategies"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Strategy
type Writer struct {
	repository repository.Repository
	validator  validator.ReceiptValidator
	mapper     mapper.ReceiptMapper
}

var _ strategies.WriteStrategy = (*Writer)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) strategies.WriteStrategy {
	return &Writer{repository: repo, validator: rules, mapper: mapping}
}

func (strategy *Writer) Authorize(ctx context.Context, state *flows.Write) corepipeline.Outcome[corepipeline.Empty] {
	execution, err := helpers.Authorize(ctx, state.Target, capability.ReceiptWrite)
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	state.WorkloadID = execution.WorkloadID
	if utils.IsNull(strategy.repository) || utils.IsNull(strategy.validator) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[corepipeline.Empty](coreerrors.NewError(definitions.ReceiptUnavailable))
	}

	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Writer) Prepare(_ context.Context, state *flows.Write) corepipeline.Outcome[corepipeline.Empty] {
	validated, err := coreannotation.Process(state.Request, strategy.validator.WriteRules())
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](err)
	}
	state.Request = validated
	return corepipeline.Next[corepipeline.Empty]()
}

func (strategy *Writer) Persist(ctx context.Context, state *flows.Write) corepipeline.Outcome[corepipeline.Empty] {
	err := strategy.repository.Insert(ctx, strategy.mapper.ToEntity(state.Target, state.WorkloadID, state.Request))
	if errors.Is(err, repository.ErrConflict) {
		return corepipeline.Fail[corepipeline.Empty](coreerrors.NewError(definitions.ReceiptConflict))
	}
	if err != nil {
		return corepipeline.Fail[corepipeline.Empty](coreerrors.Wrap(definitions.ReceiptUnavailable, err))
	}
	return corepipeline.Return(corepipeline.Empty{}, false)
}
