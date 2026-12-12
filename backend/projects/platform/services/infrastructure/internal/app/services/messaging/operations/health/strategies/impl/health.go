package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	healthstrategies "grovehub/services/infrastructure/internal/app/services/messaging/operations/health/strategies"
	providerstrategies "grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

// @Strategy
type healthStrategy struct{ provider providerstrategies.Strategy }

var _ healthstrategies.Strategy = (*healthStrategy)(nil)

func New(provider providerstrategies.Strategy) healthstrategies.Strategy {
	return &healthStrategy{provider: provider}
}
func (strategy *healthStrategy) Execute(ctx context.Context) error {
	if utils.IsNull(strategy) || utils.IsNull(strategy.provider) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return strategy.provider.Health(ctx)
}
