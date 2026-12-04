package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

// @Strategy
type Registration interface {
	Authorize(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult]
	Idempotency(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult]
	ResolvePerson(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult]
	Persist(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult]
}
