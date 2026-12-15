package impl

import (
	"sync"

	"grovehub/libs/core/utils"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	changedproducer "grovehub/services/integration/internal/app/events/producers/connection"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	watchstrategies "grovehub/services/integration/internal/app/services/connection/operations/watch/strategies"
	connectionvalidator "grovehub/services/integration/internal/app/validators/connection"
)

// @Strategy
type watchStrategy struct {
	repository      connectionrepo.ConnectionRepository
	watchRepository watchrepo.WatchRepository
	gmail           mailcapability.Watcher
	pushTopic       string
	events          changedproducer.ChangedProducer
	tokens          oauth.TokenProvider
	validator       connectionvalidator.ConnectionValidator
	renewalMu       sync.Mutex
	renewalCursor   string
}

var _ watchstrategies.Strategy = (*watchStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, watches watchrepo.WatchRepository, gmailClient mailcapability.Watcher, topic string, events changedproducer.ChangedProducer, tokens oauth.TokenProvider, validator connectionvalidator.ConnectionValidator) watchstrategies.Strategy {
	return &watchStrategy{
		repository:      repository,
		watchRepository: watches,
		gmail:           gmailClient,
		pushTopic:       topic,
		events:          events,
		tokens:          tokens,
		validator:       validator,
	}
}

func (s *watchStrategy) pushConfigured() bool {
	return !utils.IsNull(s) && !utils.IsNull(s.gmail) && s.pushTopic != ""
}
