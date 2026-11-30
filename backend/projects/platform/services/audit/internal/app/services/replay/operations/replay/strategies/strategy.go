package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/services/replay/operations/replay/flows"
)

// @Strategy
type ReplayStrategy interface {
	Prepare(context.Context, *flows.Replay) corepipeline.Outcome[dto.Result]
	Resolve(context.Context, *flows.Replay) corepipeline.Outcome[dto.Result]
	Apply(context.Context, *flows.Replay) corepipeline.Outcome[dto.Result]
}
