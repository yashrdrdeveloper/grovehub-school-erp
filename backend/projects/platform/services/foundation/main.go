// Package foundation exposes the service bootstrap and explicit client capabilities.
package foundation

import (
	"grovehub/services/foundation/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/foundation/internal/app/bootstrap/impl"
)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

