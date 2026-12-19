package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/adapters/integration/identity"
	integrationidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/identity"
	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

type adapter struct{ client integrationidentity.Client }

var _ identityadapter.Adapter = (*adapter)(nil)

func New(client integrationidentity.Client) identityadapter.Adapter { return &adapter{client: client} }

func (a *adapter) CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error) {
	return a.client.CreateAccount(ctx, input)
}

func (a *adapter) GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error) {
	return a.client.GetAccount(ctx, input)
}

func (a *adapter) SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error) {
	return a.client.SearchAccounts(ctx, input)
}

func (a *adapter) RegisterCapabilities(ctx context.Context, input projectcatalog.RegisterContract) (projectcatalog.Result, error) {
	return a.client.RegisterCapabilities(ctx, input)
}

func (a *adapter) ActivateCapabilities(ctx context.Context, input projectcatalog.ActivateContract) (projectcatalog.ActivationResult, error) {
	return a.client.ActivateCapabilities(ctx, input)
}

func (a *adapter) SetEntitlement(ctx context.Context, input projectcatalog.EntitlementContract) (projectcatalog.EntitlementResult, error) {
	return a.client.SetEntitlement(ctx, input)
}

func (a *adapter) ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionContract) (projectcatalog.ProvisionResult, error) {
	return a.client.ProvisionCapabilities(ctx, input)
}

func (a *adapter) Login(ctx context.Context, input identityauth.Login) (identityauth.LoginGrant, error) {
	return a.client.Login(ctx, identityauth.LoginRequest{RequestBody: input})
}
