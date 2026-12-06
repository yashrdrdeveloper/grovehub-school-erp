package impl

import (
	"sync"

	changedproducer "grovehub/services/integration/internal/app/events/producers/connection"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	watchrepo "grovehub/services/integration/internal/app/repository/watch"
	oauth "grovehub/services/integration/internal/app/services/connection/operations/oauth"
	watchstrategies "grovehub/services/integration/internal/app/services/connection/operations/watch/strategies"
)

// @Strategy
type watchStrategy struct {
	repository      connectionrepo.ConnectionRepository
	watchRepository watchrepo.WatchRepository
	gmail           *gmail.Client
	pushTopic       string
	events          changedproducer.ChangedProducer
	tokens          oauth.TokenProvider
	renewalMu       sync.Mutex
	renewalCursor   string
}

var _ watchstrategies.Strategy = (*watchStrategy)(nil)

func New(repository connectionrepo.ConnectionRepository, watches watchrepo.WatchRepository, gmailClient *gmail.Client, topic string, events changedproducer.ChangedProducer, tokens oauth.TokenProvider) watchstrategies.Strategy {
	return &watchStrategy{
		repository:      repository,
		watchRepository: watches,
		gmail:           gmailClient,
		pushTopic:       topic,
		events:          events,
		tokens:          tokens,
	}
}

func (s *watchStrategy) pushConfigured() bool {
	return s.gmail != nil && s.pushTopic != ""
}
