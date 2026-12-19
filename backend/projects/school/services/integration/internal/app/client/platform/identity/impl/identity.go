package impl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	platformhttp "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/helpers"
	platformidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/identity"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/identity/constants"
	coregateway "grovehub/libs/core/edgegateway"
	"grovehub/libs/core/search"
	platformsession "grovehub/libs/platform/session"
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

func (c *client) Login(ctx context.Context, input identityauth.LoginRequest) (identityauth.LoginGrant, error) {
	headers := make(http.Header)
	headers.Set(coregateway.ProjectIDHeader, input.RequestBody.ProjectID)
	result, responseHeaders, err := platformhttp.CallWithResponseHeaders[identityauth.LoginData](ctx, c.http, c.baseURL, http.MethodPost, constants.LoginPath, struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}{input.RequestBody.Identifier, input.RequestBody.Password}, headers)
	if err != nil {
		return identityauth.LoginGrant{}, err
	}
	var grant identityauth.LoginGrant
	grant.Data = result
	for _, cookie := range (&http.Response{Header: responseHeaders}).Cookies() {
		switch cookie.Name {
		case platformsession.AccessCookie:
			grant.AccessToken = cookie.Value
		case platformsession.RefreshCookie:
			grant.RefreshToken = cookie.Value
		case platformsession.CSRFName:
			grant.CSRFToken = cookie.Value
		}
	}
	if grant.AccessToken == "" || grant.RefreshToken == "" || grant.CSRFToken == "" {
		return identityauth.LoginGrant{}, fmt.Errorf("Platform login did not issue required session cookies")
	}
	return grant, nil
}
