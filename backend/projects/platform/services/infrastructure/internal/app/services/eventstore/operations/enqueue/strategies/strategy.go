package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/flows"
)

// @Strategy
type EnqueueStrategy interface {
	Validate(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}]
	Bind(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}]
	Map(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}]
	Persist(ctx context.Context, state *flows.Enqueue) corepipeline.Outcome[struct{}]
}
