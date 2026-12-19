package impl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	platformhttp "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/helpers"
	platformregistry "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/registry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/platform/registry/constants"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type client struct {
	baseURL string
	http    *http.Client
}

var _ platformregistry.Client = (*client)(nil)

func New(baseURL string, httpClient *http.Client) (platformregistry.Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" || httpClient == nil {
		return nil, platformhttp.ErrConfigurationRequired
	}
	return &client{baseURL: baseURL, http: httpClient}, nil
}

func (c *client) GetProject(ctx context.Context, input project.GetRequest) (project.Response, error) {
	path := fmt.Sprintf(constants.ProjectGetPath, url.PathEscape(input.Params.ProjectID))
	return platformhttp.Call[project.Response](ctx, c.http, c.baseURL, http.MethodGet, path, nil)
}

func (c *client) ChangeProjectStatus(ctx context.Context, input project.StatusRequest) (project.Response, error) {
	path := fmt.Sprintf(constants.ProjectStatusPath, url.PathEscape(input.Params.ProjectID))
	return platformhttp.Call[project.Response](ctx, c.http, c.baseURL, http.MethodPatch, path, input.RequestBody)
}

func (c *client) GetTenant(ctx context.Context, input tenant.GetRequest) (tenant.Response, error) {
	path := fmt.Sprintf(constants.TenantGetPath, url.PathEscape(input.Params.ProjectID), url.PathEscape(input.Params.TenantID))
	return platformhttp.Call[tenant.Response](ctx, c.http, c.baseURL, http.MethodGet, path, nil)
}

func (c *client) CreateTenant(ctx context.Context, input tenant.CreateRequest) (tenant.Response, error) {
	path := fmt.Sprintf(constants.TenantCreatePath, url.PathEscape(input.Params.ProjectID))
	return platformhttp.Call[tenant.Response](ctx, c.http, c.baseURL, http.MethodPost, path, input.RequestBody)
}

func (c *client) ChangeTenantStatus(ctx context.Context, input tenant.StatusRequest) (tenant.Response, error) {
	path := fmt.Sprintf(constants.TenantStatusPath, url.PathEscape(input.Params.ProjectID), url.PathEscape(input.Params.TenantID))
	return platformhttp.Call[tenant.Response](ctx, c.http, c.baseURL, http.MethodPatch, path, input.RequestBody)
}
