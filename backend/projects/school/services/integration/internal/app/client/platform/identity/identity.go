// Package identity defines the signed remote Platform Identity client.
package identity

import (
	"context"

	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog"
)

type Client interface {
	CreateAccount(context.Context, account.CreateContract) (account.CreateResult, error)
	GetAccount(context.Context, account.GetRequest) (account.Account, error)
	SearchAccounts(context.Context, account.SearchRequest) (search.Result[account.Account], error)
	RegisterCapabilities(context.Context, projectcatalog.Request) (projectcatalog.Result, error)
	ActivateCapabilities(context.Context, projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error)
	SetEntitlement(context.Context, projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error)
	ProvisionCapabilities(context.Context, projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error)
	ResolveSession(context.Context, string) (identityauth.ResolveResponse, error)
	Login(context.Context, identityauth.LoginRequest) (identityauth.LoginGrant, error)
}
