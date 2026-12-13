package impl

import (
	coredatabase "grovehub/libs/core/database"
	connectionevents "grovehub/services/integration/internal/app/events/producers/connection"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	sendermailrepo "grovehub/services/integration/internal/app/repository/systemmailsender"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	actionstrategy "grovehub/services/integration/internal/app/services/connection/operations/action/strategies"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type actionStrategy struct {
	unit       coredatabase.UnitOfWork
	events     connectionevents.ActivityProducer
	senders    sendermailrepo.Repository
	repository connectionrepo.ConnectionRepository
	actions    providercontracts.ActionRegistry
	tokens     oauth.TokenProvider
	delivery   *delivery.Dispatcher
	validator  connectionvalidator.ConnectionValidator
}

var _ actionstrategy.Strategy = (*actionStrategy)(nil)

func New(unit coredatabase.UnitOfWork, events connectionevents.ActivityProducer, repository connectionrepo.ConnectionRepository, senders sendermailrepo.Repository, actions providercontracts.ActionRegistry, tokens oauth.TokenProvider, validator connectionvalidator.ConnectionValidator, dispatchers ...*delivery.Dispatcher) actionstrategy.Strategy {
	strategy := &actionStrategy{unit: unit, events: events, repository: repository, senders: senders, actions: actions, tokens: tokens, validator: validator}
	if len(dispatchers) > 0 {
		strategy.delivery = dispatchers[0]
	}
	return strategy
}
