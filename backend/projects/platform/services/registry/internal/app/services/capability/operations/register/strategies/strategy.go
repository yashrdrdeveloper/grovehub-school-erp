package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/services/capability/operations/register/flows"
)

// @Strategy
type RegisterStrategy interface {
	ValidateRequest(context.Context, *flows.Register) corepipeline.Outcome[int]
	Authorize(context.Context, *flows.Register) corepipeline.Outcome[int]
	ValidateDefinitions(context.Context, *flows.Register) corepipeline.Outcome[int]
	Persist(context.Context, *flows.Register) corepipeline.Outcome[int]
}
