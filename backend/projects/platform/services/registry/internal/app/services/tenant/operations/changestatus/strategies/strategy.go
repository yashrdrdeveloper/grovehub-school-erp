package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus/flows"
)

// @Strategy
type ChangeStatusStrategy interface {
	Validate(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant]
	Authorize(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant]
	Persist(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant]
}
