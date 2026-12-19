// Package identity defines the Internal Tool Identity dependency on Internal Tool Integration.
package identity

import (
	"context"

	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

type Adapter interface {
	CreateAccount(context.Context, account.CreateContract) (account.CreateResult, error)
	GetAccount(context.Context, account.GetRequest) (account.Account, error)
	SearchAccounts(context.Context, account.SearchRequest) (search.Result[account.Account], error)
	RegisterCapabilities(context.Context, projectcatalog.RegisterContract) (projectcatalog.Result, error)
	ActivateCapabilities(context.Context, projectcatalog.ActivateContract) (projectcatalog.ActivationResult, error)
	SetEntitlement(context.Context, projectcatalog.EntitlementContract) (projectcatalog.EntitlementResult, error)
	ProvisionCapabilities(context.Context, projectcatalog.ProvisionContract) (projectcatalog.ProvisionResult, error)
}
