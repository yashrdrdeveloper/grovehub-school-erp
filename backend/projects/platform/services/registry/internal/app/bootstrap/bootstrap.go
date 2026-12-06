// Package bootstrap defines Registry's runtime composition contract.
package bootstrap

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type Runtime interface {
	platformbootstrap.Runtime
	Authorization() authorization.Client
	TenantStateLookup() session.TenantStateLookup
	RegisterCapabilities(context.Context, []platformbootstrap.CapabilityDefinition) error
}
