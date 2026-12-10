package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/helpers/pagination"
	mappinghelpers "grovehub/services/audit/internal/app/mappers/helpers"
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/mutationreceipt"
	"grovehub/services/audit/internal/app/services/receipt/helpers"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/strategies"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Strategy
type Searcher struct {
	repository repository.Repository
	validator  validator.ReceiptValidator
	mapper     mapper.ReceiptMapper
}

var _ strategies.SearchStrategy = (*Searcher)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) strategies.SearchStrategy {
	return &Searcher{repository: repo, validator: rules, mapper: mapping}
}

func (strategy *Searcher) Authorize(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	if _, err := helpers.Authorize(ctx, state.Target, capability.ReceiptRead); err != nil {
		return corepipeline.Fail[dto.SearchPage](err)
	}
	if utils.IsNull(strategy.repository) || utils.IsNull(strategy.validator) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[dto.SearchPage](coreerrors.NewError(definitions.ReceiptUnavailable))
	}

	return corepipeline.Next[dto.SearchPage]()
}

func (strategy *Searcher) Prepare(_ context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	validated, err := coreannotation.Process(state.Request, strategy.validator.SearchRules())
	if err != nil {
		return corepipeline.Fail[dto.SearchPage](err)
	}
	state.Request = validated
	return corepipeline.Next[dto.SearchPage]()
}

func (strategy *Searcher) Query(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	values, err := strategy.repository.Search(ctx, state.Target, state.Request)
	if err != nil {
		return corepipeline.Fail[dto.SearchPage](coreerrors.Wrap(definitions.ReceiptUnavailable, err))
	}
	// Verify all rows, including the pagination lookahead, before returning any data.
	for _, value := range values {
		if value.ProjectID != state.Target.ProjectID || value.TenantID != state.Target.TenantID {
			return corepipeline.Fail[dto.SearchPage](coreerrors.NewError(definitions.ReceiptDenied))
		}
	}
	state.Rows = values
	return corepipeline.Next[dto.SearchPage]()
}

func (strategy *Searcher) MapResponse(_ context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	values, hasMore := pagination.TrimLookahead(state.Rows, state.Request.RowSize)
	page := dto.SearchPage{
		Records:    mappinghelpers.MapResponses(values, strategy.mapper.ToResponse),
		PageNumber: state.Request.PageNumber,
		RowSize:    state.Request.RowSize,
		HasMore:    hasMore,
	}
	// Restricted search responses always encode an empty array, never null.
	if utils.IsNull(page.Records) {
		page.Records = make([]dto.Response, 0)
	}
	return corepipeline.Return(page, false)
}
