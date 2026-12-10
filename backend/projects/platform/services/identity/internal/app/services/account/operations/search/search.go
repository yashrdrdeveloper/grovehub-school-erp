// Package search defines and coordinates the tenant-scoped Account Search operation.
package search

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account/operations/search/flows"
	strategies "grovehub/services/identity/internal/app/services/account/operations/search/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
)

// Operation is the stable Account Search contract.
type Operation interface {
	Execute(ctx context.Context, request coresearch.Request) (coresearch.Result[accountdto.Account], error)
}

type SearchOperation struct {
	strategy strategies.SearchStrategy
	policy   routepolicy.Authorizer
}

var _ Operation = (*SearchOperation)(nil)

func New(strategy strategies.SearchStrategy, policy routepolicy.Authorizer) Operation {
	return &SearchOperation{strategy: strategy, policy: policy}
}

// @ChainOfResponsibility
func (operation *SearchOperation) Execute(ctx context.Context, request coresearch.Request) (coresearch.Result[accountdto.Account], error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.strategy) || utils.IsNull(operation.policy) {
		return coresearch.Result[accountdto.Account]{}, authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, routepolicyconstants.AccountSearch); err != nil {
		return coresearch.Result[accountdto.Account]{}, err
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Search{Request: request},
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.Hydrate,
	)
	return result, err
}
