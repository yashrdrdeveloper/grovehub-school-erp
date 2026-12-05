package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/accessor/identity"
	authorizationconstants "grovehub/services/audit/internal/app/constants/authorization"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
	mapper "grovehub/services/audit/internal/app/mappers/activity"
	repo "grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/services/activity/helpers"
	"grovehub/services/audit/internal/app/services/activity/operations/search/flows"
	"grovehub/services/audit/internal/app/services/activity/operations/search/strategies"
	validator "grovehub/services/audit/internal/app/validators/activity"
	validatorconstants "grovehub/services/audit/internal/app/validators/activity/constants"
)

// @Strategy
type Searcher struct {
	repository repo.Repository
	access     identity.Accessor
	validator  validator.ActivityValidator
	mapper     mapper.ActivityMapper
}

var _ strategies.SearchStrategy = (*Searcher)(nil)

func New(repository repo.Repository, access identity.Accessor, rules validator.ActivityValidator, mapping mapper.ActivityMapper) strategies.SearchStrategy {
	return &Searcher{
		repository: repository,
		access:     access,
		validator:  rules,
		mapper:     mapping,
	}
}

func (strategy *Searcher) Authorize(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.Page] {
	actor, ok := session.PrincipalFrom(ctx)
	if !ok || utils.IsInvalidUUID(actor.ProjectID) || utils.IsEmpty(actor.TenantID) ||
		utils.IsNull(strategy.access) || utils.IsNull(strategy.repository) ||
		utils.IsNull(strategy.validator) || utils.IsNull(strategy.mapper) {
		return corepipeline.Fail[dto.Page](definitions.ErrForbidden)
	}

	state.ProjectID = actor.ProjectID
	state.TenantID = actor.TenantID
	if state.Request.Scope == validatorconstants.ScopeMe {
		if utils.IsInvalidUUID(actor.AccountID) {
			return corepipeline.Fail[dto.Page](definitions.ErrForbidden)
		}
		state.SelfAccountID = actor.AccountID
	} else {
		decision, err := strategy.access.Check(ctx, identity.CheckRequest{Permissions: []string{authorizationconstants.ActivityView}})
		if err != nil || len(decision.Permissions) != 1 ||
			decision.Permissions[0].Code != authorizationconstants.ActivityView || !decision.Permissions[0].Allowed {
			return corepipeline.Fail[dto.Page](definitions.ErrForbidden)
		}
	}
	return corepipeline.Next[dto.Page]()
}

func (strategy *Searcher) Prepare(_ context.Context, state *flows.Search) corepipeline.Outcome[dto.Page] {
	query, err := strategy.validator.Normalize(state.Request)
	if err != nil {
		return corepipeline.Fail[dto.Page](err)
	}
	state.Query = query
	return corepipeline.Next[dto.Page]()
}

func (strategy *Searcher) Query(ctx context.Context, state *flows.Search) corepipeline.Outcome[dto.Page] {
	rows, err := strategy.repository.Search(ctx, state.ProjectID, state.TenantID, state.SelfAccountID, state.Query)
	if err != nil {
		return corepipeline.Fail[dto.Page](coreerrors.Wrap(definitions.Internal, err))
	}
	state.Rows = rows
	return corepipeline.Next[dto.Page]()
}

func (strategy *Searcher) MapResponse(_ context.Context, state *flows.Search) corepipeline.Outcome[dto.Page] {
	rows := state.Rows
	result := dto.Page{
		Items:    strategy.mapper.ToResponses(rows.Items),
		PageInfo: coresearch.NewPageResponse(state.Query, rows),
	}
	if rows.HasNext && utils.IsNotEmpty(rows.Items) {
		cursor, err := helpers.NextCursor(state.Query, state.Request.PageInfo, rows.Items[len(rows.Items)-1])
		if err != nil {
			return corepipeline.Fail[dto.Page](coreerrors.Wrap(definitions.Internal, err))
		}
		result.PageInfo.NextCursor = cursor
	}
	return corepipeline.Return(result, false)
}
