// Package bootstrap defines Integration's composition boundary.
package bootstrap

import (
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	integrationclient "grovehub/services/integration/client/connection"
	mailclient "grovehub/services/integration/client/mail"
)

// Runtime owns Integration's controllers, typed client, verifier, and workers.
type Runtime interface {
	platformbootstrap.Runtime
	Client() integrationclient.Client
	MailClient() mailclient.Client
	coregateway.WorkloadVerifier
}

type Builder interface {
	Build() (Runtime, error)
}
