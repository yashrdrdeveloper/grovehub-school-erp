// Package registry defines Integration's dependency on authoritative platform
// authorization and tenant state.
package registry

import (
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/session"
)

type Accessor interface {
	Authorization() authorization.Verifier
	TenantState() session.TenantStateLookup
}
