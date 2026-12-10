package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	resolveflow "grovehub/services/foundation/internal/app/services/person/operations/resolve/flows"
)

// @Strategy
type ResolveStrategy interface {
	Lookup(ctx context.Context, state *resolveflow.Resolve) corepipeline.Outcome[persondto.Person]
	Create(ctx context.Context, state *resolveflow.Resolve) corepipeline.Outcome[persondto.Person]
}
