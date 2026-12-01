package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search/flows"
)

// @Strategy
type SearchStrategy interface {
	Authorize(context.Context, *flows.Search) corepipeline.Outcome[dto.SearchPage]
	Prepare(context.Context, *flows.Search) corepipeline.Outcome[dto.SearchPage]
	Query(context.Context, *flows.Search) corepipeline.Outcome[dto.SearchPage]
	MapResponse(context.Context, *flows.Search) corepipeline.Outcome[dto.SearchPage]
}
