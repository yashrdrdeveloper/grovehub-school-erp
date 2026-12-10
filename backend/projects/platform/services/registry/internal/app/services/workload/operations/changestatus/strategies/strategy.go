package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus/flows"
)

// @Strategy
type ChangeStatusStrategy interface {
	Authorize(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Workload]
	Validate(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Workload]
	Persist(context.Context, *flows.ChangeStatus) corepipeline.Outcome[entity.Workload]
}
