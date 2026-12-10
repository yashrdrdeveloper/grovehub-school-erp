package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/project/operations/create/flows"
)

// @Strategy
type CreateStrategy interface {
	Validate(context.Context, *flows.Create) corepipeline.Outcome[entity.Project]
	Authorize(context.Context, *flows.Create) corepipeline.Outcome[entity.Project]
	Prepare(context.Context, *flows.Create) corepipeline.Outcome[entity.Project]
	Persist(context.Context, *flows.Create) corepipeline.Outcome[entity.Project]
}
