package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/workload/operations/create/flows"
)

// @Strategy
type CreateStrategy interface {
	Authorize(context.Context, *flows.Create) corepipeline.Outcome[entity.Workload]
	Validate(context.Context, *flows.Create) corepipeline.Outcome[entity.Workload]
	Prepare(context.Context, *flows.Create) corepipeline.Outcome[entity.Workload]
	Persist(context.Context, *flows.Create) corepipeline.Outcome[entity.Workload]
}
