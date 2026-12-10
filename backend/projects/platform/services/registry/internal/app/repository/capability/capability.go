package capability

import (
	"context"

	"grovehub/libs/platform/scope"
)

// Registration is the SQL repository input for a capability definition.
// It is not a persistence entity: registry.capabilities is managed by SQL.
type Registration struct {
	Code                 string
	Scope                scope.Level
	RegisteredByWorkload string
}

// @Repository entity=Capability
type Repository interface {
	Register(context.Context, []Registration) (int, error)
	RegisterBootstrap(context.Context, []Registration) (int, error)
}
