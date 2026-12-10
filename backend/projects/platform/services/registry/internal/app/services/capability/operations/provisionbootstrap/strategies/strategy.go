package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/flows"
)

// @Strategy
type ProvisionBootstrapStrategy interface {
	Validate(context.Context, *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}]
	Prepare(context.Context, *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}]
	Persist(context.Context, *flows.ProvisionBootstrap) corepipeline.Outcome[struct{}]
}
