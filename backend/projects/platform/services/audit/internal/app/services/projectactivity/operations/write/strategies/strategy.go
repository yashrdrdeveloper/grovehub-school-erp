package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/write/flows"
)

// @Strategy
type WriteStrategy interface {
	Authorize(context.Context, *flows.Write) corepipeline.Outcome[corepipeline.Empty]
	Prepare(context.Context, *flows.Write) corepipeline.Outcome[corepipeline.Empty]
	Persist(context.Context, *flows.Write) corepipeline.Outcome[corepipeline.Empty]
}
