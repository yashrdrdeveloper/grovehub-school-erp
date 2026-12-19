package identity

import (
	"context"

	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
)

// @Client identityClient
type Client interface {
	// @RequestLine POST /restricted/integration/identity/accounts
	CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error)
	// @RequestLine GET /restricted/integration/identity/accounts/{accountId}
	GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error)
	// @RequestLine POST /restricted/integration/identity/accounts/search
	SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error)
	// @RequestLine POST /restricted/integration/identity/capabilities/register
	RegisterCapabilities(ctx context.Context, input projectcatalog.RegisterContract) (projectcatalog.Result, error)
	// @RequestLine POST /restricted/integration/identity/capabilities/activate
	ActivateCapabilities(ctx context.Context, input projectcatalog.ActivateContract) (projectcatalog.ActivationResult, error)
	// @RequestLine POST /restricted/integration/identity/capabilities/entitlements
	SetEntitlement(ctx context.Context, input projectcatalog.EntitlementContract) (projectcatalog.EntitlementResult, error)
	// @RequestLine POST /restricted/integration/identity/capabilities/provision
	ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionContract) (projectcatalog.ProvisionResult, error)
	// @RequestLine POST /restricted/integration/identity/auth/login
	Login(ctx context.Context, input identityauth.LoginRequest) (identityauth.LoginGrant, error)
}
