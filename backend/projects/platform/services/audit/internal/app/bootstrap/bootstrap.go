package bootstrap

import "grovehub/libs/core/module"

type Runtime interface {
	module.Module
	Ready() bool
}

// Bootstrap constructs a runtime from its supplied dependencies.
type Bootstrap interface {
	Build() (Runtime, error)
}
