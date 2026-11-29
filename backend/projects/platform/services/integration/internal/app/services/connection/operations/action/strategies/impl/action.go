package impl

import (
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	actionstrategy "grovehub/services/integration/internal/app/services/connection/operations/action/strategies"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
)

// @Strategy
type actionStrategy struct {
	repository connectionrepo.ConnectionRepository
	actions    providercontracts.ActionRegistry
	tokens     oauth.TokenProvider
	delivery   *delivery.Dispatcher
}

var _ actionstrategy.Strategy = (*actionStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, actions providercontracts.ActionRegistry, tokens oauth.TokenProvider, dispatchers ...*delivery.Dispatcher) actionstrategy.Strategy {
	strategy := &actionStrategy{repository: repository, actions: actions, tokens: tokens}
	if len(dispatchers) > 0 {
		strategy.delivery = dispatchers[0]
	}
	return strategy
}
