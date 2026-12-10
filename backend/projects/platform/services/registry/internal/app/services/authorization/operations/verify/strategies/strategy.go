package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	verifyflow "grovehub/services/registry/internal/app/services/authorization/operations/verify/flows"
)

// @Strategy
type VerifyStrategy interface {
	Validate(ctx context.Context, state *verifyflow.Verify) corepipeline.Outcome[context.Context]
	Resolve(ctx context.Context, state *verifyflow.Verify) corepipeline.Outcome[context.Context]
	Verify(ctx context.Context, state *verifyflow.Verify) corepipeline.Outcome[context.Context]
	Bind(ctx context.Context, state *verifyflow.Verify) corepipeline.Outcome[context.Context]
}
