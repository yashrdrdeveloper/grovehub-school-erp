package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/audit/internal/app/events/consumers/activity/operations/process/flows"
)

// @Strategy
type ProcessStrategy interface {
	Project(context.Context, *flows.Process) corepipeline.Outcome[string]
	VerifyDelivery(context.Context, *flows.Process) corepipeline.Outcome[string]
	Persist(context.Context, *flows.Process) corepipeline.Outcome[string]
}
