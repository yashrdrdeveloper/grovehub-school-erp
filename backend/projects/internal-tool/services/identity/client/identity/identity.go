// Package identity exposes Internal Tool Identity operations to other Internal Tool services.
package identity

import (
	"context"

	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

// @Client internalToolIdentityClient
type Client interface {
	// @RequestLine POST /protected/identity/accounts
	CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error)
	// @RequestLine GET /protected/identity/accounts/{accountId}
	GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error)
	// @RequestLine POST /protected/identity/accounts/search
	SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error)
	// @RequestLine POST /restricted/identity/capabilities/register
	RegisterCapabilities(ctx context.Context, input projectcatalog.RegisterContract) (projectcatalog.Result, error)
	// @RequestLine POST /restricted/identity/capabilities/activate
	ActivateCapabilities(ctx context.Context, input projectcatalog.ActivateContract) (projectcatalog.ActivationResult, error)
	// @RequestLine POST /restricted/identity/capabilities/entitlements
	SetEntitlement(ctx context.Context, input projectcatalog.EntitlementContract) (projectcatalog.EntitlementResult, error)
	// @RequestLine POST /restricted/identity/capabilities/provision
	ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionContract) (projectcatalog.ProvisionResult, error)
}
