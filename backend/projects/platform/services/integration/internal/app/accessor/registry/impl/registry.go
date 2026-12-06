package impl

import (
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/accessor/registry"
)

type accessor struct {
	authorization authorization.Verifier
	tenantState   session.TenantStateLookup
}

var _ registry.Accessor = (*accessor)(nil)

func New(authorization authorization.Verifier, tenantState session.TenantStateLookup) registry.Accessor {
	return &accessor{authorization: authorization, tenantState: tenantState}
}

func (a *accessor) Authorization() authorization.Verifier  { return a.authorization }
func (a *accessor) TenantState() session.TenantStateLookup { return a.tenantState }
