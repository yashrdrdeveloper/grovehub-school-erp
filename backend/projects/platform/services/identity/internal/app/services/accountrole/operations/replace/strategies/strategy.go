package strategies

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace/flows"
)

// @Strategy
type ReplaceStrategy interface {
	Ready() bool
	LockAccount(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	LoadCurrent(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	LockCandidates(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	LoadCandidates(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	ValidateCandidates(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	ValidateDelegation(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	DetectNoChange(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	Persist(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
	Refresh(context.Context, *flows.Replace) corepipeline.Outcome[accountrole.Assignment]
}
