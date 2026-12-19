package impl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	platformhttp "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/platform/helpers"
	platformidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/platform/identity"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/platform/identity/constants"
	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog"
)

type client struct {
	baseURL string
	http    *http.Client
}

var _ platformidentity.Client = (*client)(nil)

func New(baseURL string, httpClient *http.Client) (platformidentity.Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || httpClient == nil {
		return nil, platformhttp.ErrConfigurationRequired
	}
	return &client{baseURL: baseURL, http: httpClient}, nil
}

func (c *client) CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error) {
	return platformhttp.Call[account.CreateResult](ctx, c.http, c.baseURL, http.MethodPost, constants.AccountCreatePath, input.RequestBody)
}

func (c *client) GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error) {
	path := fmt.Sprintf(constants.AccountGetPath, url.PathEscape(input.Params.AccountID))
	return platformhttp.Call[account.Account](ctx, c.http, c.baseURL, http.MethodGet, path, nil)
}

func (c *client) SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error) {
	return platformhttp.Call[search.Result[account.Account]](ctx, c.http, c.baseURL, http.MethodPost, constants.AccountSearchPath, input.RequestBody)
}

func (c *client) RegisterCapabilities(ctx context.Context, input projectcatalog.Request) (projectcatalog.Result, error) {
	return platformhttp.Call[projectcatalog.Result](ctx, c.http, c.baseURL, http.MethodPost, constants.CapabilityRegister, input)
}

func (c *client) ActivateCapabilities(ctx context.Context, input projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	return platformhttp.Call[projectcatalog.ActivationResult](ctx, c.http, c.baseURL, http.MethodPost, constants.CapabilityActivate, input)
}

func (c *client) SetEntitlement(ctx context.Context, input projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	return platformhttp.Call[projectcatalog.EntitlementResult](ctx, c.http, c.baseURL, http.MethodPost, constants.CapabilityEntitlement, input)
}

func (c *client) ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
	return platformhttp.Call[projectcatalog.ProvisionResult](ctx, c.http, c.baseURL, http.MethodPost, constants.CapabilityProvision, input)
}

func (c *client) ResolveSession(ctx context.Context, proof string) (identityauth.ResolveResponse, error) {
	headers := make(http.Header)
	headers.Set(constants.IdentityProofHeader, proof)
	return platformhttp.CallWithHeaders[identityauth.ResolveResponse](ctx, c.http, c.baseURL, http.MethodPost, constants.SessionResolvePath, struct{}{}, headers)
}
