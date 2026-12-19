// Package projectcatalog defines Internal Tool Identity project catalog use cases.
package projectcatalog

import (
	"context"

	projectcatalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type Service interface {
	Register(context.Context, projectcatalogdto.RegisterContract) (projectcatalogdto.Result, error)
	Activate(context.Context, projectcatalogdto.ActivateContract) (projectcatalogdto.ActivationResult, error)
	SetEntitlement(context.Context, projectcatalogdto.EntitlementContract) (projectcatalogdto.EntitlementResult, error)
	Provision(context.Context, projectcatalogdto.ProvisionContract) (projectcatalogdto.ProvisionResult, error)
}
