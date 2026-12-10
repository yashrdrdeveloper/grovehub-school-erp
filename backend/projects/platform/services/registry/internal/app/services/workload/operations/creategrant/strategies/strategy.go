package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant/flows"
)

// @Strategy
type CreateGrantStrategy interface {
	Authorize(context.Context, *flows.CreateGrant) corepipeline.Outcome[string]
	Validate(context.Context, *flows.CreateGrant) corepipeline.Outcome[string]
	Prepare(context.Context, *flows.CreateGrant) corepipeline.Outcome[string]
	Persist(context.Context, *flows.CreateGrant) corepipeline.Outcome[string]
}
