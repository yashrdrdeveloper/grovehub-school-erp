package impl

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	platformhelpers "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/helpers"
	registryadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/registry"
	platformregistry "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/registry"
	platformregistryimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/registry/impl"
	coregateway "grovehub/libs/core/gateway"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type adapter struct {
	client    platformregistry.Client
	projectID string
}

var _ registryadapter.Adapter = (*adapter)(nil)

func New(client platformregistry.Client) registryadapter.Adapter { return &adapter{client: client} }

func NewRemote(config platformhelpers.WorkloadConfig) (registryadapter.Adapter, error) {
	projectID := strings.TrimSpace(config.ProjectID)
	if projectID == "" {
		return nil, platformhelpers.ErrProjectIDRequired
	}
	client, err := platformhelpers.NewWorkloadHTTPClient(config, delegatedClaims(projectID))
	if err != nil {
		return nil, err
	}
	remote, err := platformregistryimpl.New(config.Origin, client)
	if err != nil {
		return nil, err
	}
	return &adapter{client: remote, projectID: projectID}, nil
}

func (a *adapter) GetProject(ctx context.Context, input project.GetRequest) (project.Response, error) {
	input.Params.ProjectID = a.projectID
	return a.client.GetProject(ctx, input)
}
func (a *adapter) ChangeProjectStatus(ctx context.Context, input project.StatusRequest) (project.Response, error) {
	input.Params.ProjectID = a.projectID
	return a.client.ChangeProjectStatus(ctx, input)
}
func (a *adapter) GetTenant(ctx context.Context, input tenant.GetRequest) (tenant.Response, error) {
	input.Params.ProjectID = a.projectID
	return a.client.GetTenant(ctx, input)
}
func (a *adapter) CreateTenant(ctx context.Context, input tenant.CreateRequest) (tenant.Response, error) {
	input.Params.ProjectID = a.projectID
	return a.client.CreateTenant(ctx, input)
}
func (a *adapter) ChangeTenantStatus(ctx context.Context, input tenant.StatusRequest) (tenant.Response, error) {
	input.Params.ProjectID = a.projectID
	return a.client.ChangeTenantStatus(ctx, input)
}

func delegatedClaims(projectID string) platformhelpers.WorkloadPolicy {
	return func(request *http.Request) (coregateway.WorkloadClaims, error) {
		if request == nil || request.URL == nil {
			return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
		}
		parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
		if len(parts) < 4 || parts[0] != "registry" || parts[1] != "restricted" || parts[2] != "projects" || parts[3] != projectID {
			return coregateway.WorkloadClaims{}, coregateway.ErrWorkloadDenied
		}
		capability, targetScope, tenantID := "", "PROJECT", ""
		switch {
		case len(parts) == 4 && request.Method == http.MethodGet:
			capability = "registry.project.read"
		case len(parts) == 5 && parts[4] == "status" && request.Method == http.MethodPatch:
			capability = "registry.project.status"
		case len(parts) == 5 && parts[4] == "tenants" && request.Method == http.MethodPost:
			capability = "registry.tenant.create"
		case len(parts) == 6 && parts[4] == "tenants" && request.Method == http.MethodGet:
			capability, targetScope, tenantID = "registry.tenant.read", "TENANT", parts[5]
		case len(parts) == 7 && parts[4] == "tenants" && parts[6] == "status" && request.Method == http.MethodPatch:
			capability, targetScope, tenantID = "registry.tenant.status", "TENANT", parts[5]
		}
		if capability == "" || (targetScope == "TENANT" && tenantID == "") {
			return coregateway.WorkloadClaims{}, fmt.Errorf("%w: unsupported Registry request", coregateway.ErrWorkloadDenied)
		}
		return platformhelpers.DelegatedClaims(request.Context(), request, capability, targetScope, projectID, tenantID)
	}
}
