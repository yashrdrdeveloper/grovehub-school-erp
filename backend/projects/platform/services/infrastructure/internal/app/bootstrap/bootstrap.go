package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	client "grovehub/services/infrastructure/client/messaging"
)

// Runtime exposes Infrastructure's transport-neutral clients and owns its worker.
type Runtime interface {
	platformbootstrap.Runtime
	MessagingClient() client.Client
	EventStore() client.EventStore
}

type Builder interface {
	Build() (Runtime, error)
}
