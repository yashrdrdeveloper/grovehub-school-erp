package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/tenant/operations/create/flows"
)

// @Strategy
type CreateStrategy interface {
	Validate(context.Context, *flows.Create) corepipeline.Outcome[entity.Tenant]
	Authorize(context.Context, *flows.Create) corepipeline.Outcome[entity.Tenant]
	Prepare(context.Context, *flows.Create) corepipeline.Outcome[entity.Tenant]
	Persist(context.Context, *flows.Create) corepipeline.Outcome[entity.Tenant]
}
