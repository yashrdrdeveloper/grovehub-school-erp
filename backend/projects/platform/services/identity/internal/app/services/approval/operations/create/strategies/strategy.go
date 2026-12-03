package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval/operations/create/flows"
)

// @Strategy
type Creation interface {
	Authorize(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest]
	Idempotency(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest]
	Validate(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest]
	ResolvePolicy(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest]
	Persist(ctx context.Context, flow *flows.Create) corepipeline.Outcome[entity.ApprovalRequest]
}
