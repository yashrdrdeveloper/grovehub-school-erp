package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/get/flows"
)

// @Strategy
type GetStrategy interface {
	Authorize(context.Context, *flows.Get) corepipeline.Outcome[dto.Response]
	Prepare(context.Context, *flows.Get) corepipeline.Outcome[dto.Response]
	Query(context.Context, *flows.Get) corepipeline.Outcome[dto.Response]
	MapResponse(context.Context, *flows.Get) corepipeline.Outcome[dto.Response]
}
