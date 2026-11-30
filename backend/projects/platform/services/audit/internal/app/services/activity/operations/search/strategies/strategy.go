package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/services/activity/operations/search/flows"
)

// @Strategy
type SearchStrategy interface {
	Authorize(context.Context, *flows.Search) corepipeline.Outcome[dto.Page]
	Prepare(context.Context, *flows.Search) corepipeline.Outcome[dto.Page]
	Query(context.Context, *flows.Search) corepipeline.Outcome[dto.Page]
	MapResponse(context.Context, *flows.Search) corepipeline.Outcome[dto.Page]
}
