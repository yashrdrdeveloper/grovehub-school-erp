package bootstrap

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Runtime interface {
	platformbootstrap.Runtime
}

// Bootstrap constructs a runtime from its supplied dependencies.
type Builder interface {
	Build(context.Context) (Runtime, error)
}
