package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	capability "grovehub/services/audit/internal/app/constants/capability"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	mapper "grovehub/services/audit/internal/app/mappers/projectactivity"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/helpers"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search/flows"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search/strategies"
	validator "grovehub/services/audit/internal/app/validators/projectactivity"
)

// @Strategy
type Searcher struct {
	repository repository.Repository
	validator validator.ProjectActivityValidator
	mapper mapper.ProjectActivityMapper
}

var _ strategies.SearchStrategy = (*Searcher)(nil)

func New(repo repository.Repository, rules validator.ProjectActivityValidator, mapping mapper.ProjectActivityMapper) strategies.SearchStrategy {
	return &Searcher{repository: repo, validator: rules, mapper: mapping}
}

func (strategy *Searcher) Authorize(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.SearchPage] {
	if _, err := helpers.Authorize(ctx, state.ProjectID, capability.ProjectActivityRead); err != nil {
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
	values, err := strategy.repository.Search(ctx, state.ProjectID, state.Request.RowSize+1, (state.Request.PageNumber-1)*state.Request.RowSize)
	if err != nil {
		return corepipeline.Fail[dto.SearchPage](coreerrors.Wrap(definitions.ProjectActivityUnavailable, err))
	}
	// Verify all rows, including the pagination lookahead, before returning any data.
	for _, value := range values {
		if value.ProjectID != state.ProjectID {
			return corepipeline.Fail[dto.SearchPage](coreerrors.NewError(definitions.ProjectActivityDenied))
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
