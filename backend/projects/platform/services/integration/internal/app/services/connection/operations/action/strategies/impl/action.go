package impl

import (
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	actionstrategy "grovehub/services/integration/internal/app/services/connection/operations/action/strategies"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type actionStrategy struct {
	repository connectionrepo.ConnectionRepository
	actions    providercontracts.ActionRegistry
	tokens     oauth.TokenProvider
	delivery   *delivery.Dispatcher
	validator  connectionvalidator.ConnectionValidator
}

var _ actionstrategy.Strategy = (*actionStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, actions providercontracts.ActionRegistry, tokens oauth.TokenProvider, validator connectionvalidator.ConnectionValidator, dispatchers ...*delivery.Dispatcher) actionstrategy.Strategy {
	strategy := &actionStrategy{repository: repository, actions: actions, tokens: tokens, validator: validator}
	if len(dispatchers) > 0 {
		strategy.delivery = dispatchers[0]
	}
	return strategy
}
