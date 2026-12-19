package impl

import (
	"context"
	"net/http"
	"strings"

	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	platformidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/identity"
	platformconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/identity/constants"
	platformidentityimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/identity/impl"
	coreheaders "grovehub/libs/core/edgegateway"
	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/core/search"
	platformsession "grovehub/libs/platform/session"
	account "grovehub/services/identity/client/account/dto"
	identityauth "grovehub/services/identity/client/authentication/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog"
)

type adapter struct {
	client    platformidentity.Client
	projectID string
}

var _ identityadapter.Adapter = (*adapter)(nil)

func New(client platformidentity.Client) identityadapter.Adapter { return &adapter{client: client} }

func NewRemote(config platformhelpers.WorkloadConfig) (identityadapter.Adapter, error) {
	projectID := strings.TrimSpace(config.ProjectID)
	if projectID == "" {
		return nil, platformhelpers.ErrProjectIDRequired
	}
	client, err := platformhelpers.NewWorkloadHTTPClient(config, delegatedClaims(projectID))
	if err != nil {
		return nil, err
	}
	remote, err := platformidentityimpl.New(config.Origin, client)
	if err != nil {
		return nil, err
	}
	return &adapter{client: remote, projectID: projectID}, nil
}

func (a *adapter) GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error) {
	return a.client.GetAccount(ctx, input)
}
func (a *adapter) CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error) {
	return a.client.CreateAccount(ctx, input)
}
func (a *adapter) SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error) {
	return a.client.SearchAccounts(ctx, input)
}
func (a *adapter) RegisterCapabilities(ctx context.Context, input projectcatalog.Request) (projectcatalog.Result, error) {
	return a.client.RegisterCapabilities(ctx, input)
}
func (a *adapter) ActivateCapabilities(ctx context.Context, input projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	return a.client.ActivateCapabilities(ctx, input)
}
func (a *adapter) SetEntitlement(ctx context.Context, input projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	return a.client.SetEntitlement(ctx, input)
}
func (a *adapter) ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
	return a.client.ProvisionCapabilities(ctx, input)
}

func (a *adapter) VerifyAccess(ctx context.Context, proof string) (platformsession.Principal, error) {
	resolved, err := a.client.ResolveSession(ctx, proof)
	if err != nil {
		return platformsession.Principal{}, err
	}
	if resolved.ProjectID == "" || resolved.AccountID == "" || resolved.PersonGID == "" || resolved.TenantID == "" || resolved.SessionID == "" || resolved.SessionGeneration < 1 {
		return platformsession.Principal{}, coregateway.ErrWorkloadDenied
	}
	return platformsession.Principal{
		ProjectID: resolved.ProjectID, AccountID: resolved.AccountID, PersonGID: resolved.PersonGID,
		TenantID: resolved.TenantID, SessionID: resolved.SessionID,
		SessionGeneration: resolved.SessionGeneration, Admin: resolved.Admin,
		AuthenticatedAt: resolved.AuthenticatedAt,
	}, nil
}

func (a *adapter) Login(ctx context.Context, input identityauth.Login) (identityauth.LoginGrant, error) {
	input.ProjectID = a.projectID
	return a.client.Login(ctx, identityauth.LoginRequest{RequestBody: input})
}

func delegatedClaims(projectID string) platformhelpers.WorkloadPolicy {
	return func(request *http.Request) (coregateway.WorkloadClaims, error) {
		if request == nil || request.URL == nil {
			return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
		}
		path := strings.Trim(request.URL.Path, "/")
		if request.Method == http.MethodPost && path == strings.Trim(platformconstants.SessionResolvePath, "/") {
			return coregateway.WorkloadClaims{
				TargetScope: "PROJECT", TargetProjectID: projectID,
				RequestMethod: request.Method, RequestURI: request.URL.RequestURI(),
				Scopes: []string{platformconstants.SessionResolveCapability},
			}, nil
		}
		if request.Method == http.MethodPost && path == strings.Trim(platformconstants.LoginPath, "/") {
			if request.Header.Get(coreheaders.ProjectIDHeader) != projectID {
				return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
			}
			return coregateway.WorkloadClaims{
				TargetScope: "PROJECT", TargetProjectID: projectID,
				RequestMethod: request.Method, RequestURI: request.URL.RequestURI(),
				Scopes: []string{"identity.auth.login"},
			}, nil
		}
		parts := strings.Split(path, "/")
		if request.Method == http.MethodGet && len(parts) == 4 && parts[0] == "identity" && parts[1] == "restricted" && parts[2] == "accounts" && parts[3] != "" {
			return platformhelpers.DelegatedClaims(request.Context(), request, "identity.accounts.get", "TENANT", projectID, "")
		}
		if request.Method == http.MethodPost && path == "identity/restricted/accounts" {
			return platformhelpers.DelegatedClaims(request.Context(), request, "identity.accounts.create", "TENANT", projectID, "")
		}
		if request.Method == http.MethodPost && path == "identity/restricted/accounts/search" {
			return platformhelpers.DelegatedClaims(request.Context(), request, "identity.accounts.search", "TENANT", projectID, "")
		}
		capability := ""
		if request.Method == http.MethodPost {
			switch path {
			case strings.TrimPrefix(platformconstants.CapabilityRegister, "/"):
				capability = "identity.capabilities.register"
			case strings.TrimPrefix(platformconstants.CapabilityActivate, "/"):
				capability = "identity.capabilities.activate"
			case strings.TrimPrefix(platformconstants.CapabilityEntitlement, "/"):
				capability = "identity.capabilities.entitlements"
			case strings.TrimPrefix(platformconstants.CapabilityProvision, "/"):
				capability = "identity.capabilities.provision"
			}
		}
		if capability == "" {
			return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
		}
		return platformhelpers.DelegatedClaims(request.Context(), request, capability, "PROJECT", projectID, "")
	}
}
