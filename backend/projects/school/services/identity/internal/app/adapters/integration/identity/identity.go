// Package identity defines the School Identity dependency on School Integration.
package identity

import (
	"context"

	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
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
	Login(context.Context, identityauth.Login) (identityauth.LoginGrant, error)
}
