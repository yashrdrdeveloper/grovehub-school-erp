package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	capability "grovehub/services/audit/internal/app/constants/capability"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	mapper "grovehub/services/audit/internal/app/mappers/receipt"
	repository "grovehub/services/audit/internal/app/repository/receipt"
	"grovehub/services/audit/internal/app/services/receipt/helpers"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/strategies"
	validator "grovehub/services/audit/internal/app/validators/receipt"
)

// @Strategy
type Searcher struct {
	repository repository.Repository
	validator validator.ReceiptValidator
	mapper mapper.ReceiptMapper
}

var _ strategies.SearchStrategy = (*Searcher)(nil)

func New(repo repository.Repository, rules validator.ReceiptValidator, mapping mapper.ReceiptMapper) strategies.SearchStrategy {
	return &Searcher{repository: repo, validator: rules, mapper: mapping}
}

func (strategy *Searcher) Authorize(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	if _, err := helpers.Authorize(ctx, state.Target, capability.ReceiptRead); err != nil {
		return corepipeline.Fail[dto.SearchPage](err)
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
	values := state.Rows
	page := dto.SearchPage{
		Records: make([]dto.Response, 0),
		PageNumber: state.Request.PageNumber,
		RowSize: state.Request.RowSize,
		HasMore: len(values) > state.Request.RowSize,
	}
	if page.HasMore {
		values = values[:state.Request.RowSize]
	}
	for _, value := range values {
		page.Records = append(page.Records, strategy.mapper.ToResponse(value))
	}
	return corepipeline.Return(page, false)
}
