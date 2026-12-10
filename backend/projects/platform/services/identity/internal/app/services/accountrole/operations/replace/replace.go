package replace

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace/flows"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
)

// Operation is the replace service contract.
type Operation interface {
	Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error)
}

type ReplaceOperation struct {
	guard    authority.Guard
	strategy strategies.ReplaceStrategy
}

func New(guard authority.Guard, strategy strategies.ReplaceStrategy) Operation {
	return &ReplaceOperation{guard: guard, strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ReplaceOperation) Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error) {
	request, err := helpers.NormalizeReplacement(request)
	if err != nil {
		return accountrole.Assignment{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.strategy) || !operation.strategy.Ready() {
		return accountrole.Assignment{}, authorization.ErrUnavailable
	}
	flow := flows.Replace{Request: request}
	var result accountrole.Assignment
	err = operation.guard.Run(ctx, request.TenantID, func(tx context.Context) error {
		value, _, err := corepipeline.RunService(tx, &flow,
			operation.strategy.LockAccount,
			operation.strategy.LoadCurrent,
			operation.strategy.LockCandidates,
			operation.strategy.LoadCandidates,
			operation.strategy.ValidateCandidates,
			operation.strategy.ValidateDelegation,
			operation.strategy.DetectNoChange,
			operation.strategy.Persist,
			operation.strategy.Refresh,
		)
		result = value
		return err
	})
	if err != nil {
		return accountrole.Assignment{}, err
	}
	return result, nil
}
