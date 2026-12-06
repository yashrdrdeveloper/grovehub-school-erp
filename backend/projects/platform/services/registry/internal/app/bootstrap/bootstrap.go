// Package bootstrap defines Registry's runtime composition contract.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type Runtime interface {
	platformbootstrap.Runtime
	Authorization() authorization.Client
	TenantStateLookup() session.TenantStateLookup
}
