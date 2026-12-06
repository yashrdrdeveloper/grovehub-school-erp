// Package bootstrap defines Foundation's composition contract without
// exposing repositories, controllers or event transport internals.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	foundationclient "grovehub/services/foundation/client/person"
)

// Runtime is Foundation's public module contract: common lifecycle plus its
// typed in-process Person client.
type Runtime interface {
	platformbootstrap.Runtime
	Client() foundationclient.Client
}

// Bootstrap assembles Foundation dependencies; Infrastructure owns event delivery.
type Builder interface {
	Build() (Runtime, error)
}
