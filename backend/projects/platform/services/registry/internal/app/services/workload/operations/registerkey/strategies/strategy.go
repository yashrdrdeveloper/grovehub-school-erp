package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey/flows"
)

// @Strategy
type RegisterKeyStrategy interface {
	Authorize(context.Context, *flows.RegisterKey) corepipeline.Outcome[struct{}]
	Validate(context.Context, *flows.RegisterKey) corepipeline.Outcome[struct{}]
	Decode(context.Context, *flows.RegisterKey) corepipeline.Outcome[struct{}]
	Persist(context.Context, *flows.RegisterKey) corepipeline.Outcome[struct{}]
}
