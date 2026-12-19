// Package projectcatalog defines School Integration Identity project catalog operations.
package projectcatalog

import (
	"context"

	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type Service interface {
	Register(context.Context, catalogdto.RegisterContract) (catalogdto.Result, error)
	Activate(context.Context, catalogdto.ActivateContract) (catalogdto.ActivationResult, error)
	SetEntitlement(context.Context, catalogdto.EntitlementContract) (catalogdto.EntitlementResult, error)
	Provision(context.Context, catalogdto.ProvisionContract) (catalogdto.ProvisionResult, error)
}
