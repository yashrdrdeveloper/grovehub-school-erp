package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
)

// @Strategy
type ProduceStrategy interface {
	Prepare(context.Context, *flows.Produce) corepipeline.Outcome[corepipeline.Empty]
	Project(context.Context, *flows.Produce) corepipeline.Outcome[corepipeline.Empty]
	Authorize(context.Context, *flows.Produce) corepipeline.Outcome[corepipeline.Empty]
	Enqueue(context.Context, *flows.Produce) corepipeline.Outcome[corepipeline.Empty]
}
