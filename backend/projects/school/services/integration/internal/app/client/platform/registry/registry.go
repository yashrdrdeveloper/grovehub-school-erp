// Package registry defines the signed remote Platform Registry client.
package registry

import (
	"context"

	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type Client interface {
	GetProject(context.Context, project.GetRequest) (project.Response, error)
	ChangeProjectStatus(context.Context, project.StatusRequest) (project.Response, error)
	GetTenant(context.Context, tenant.GetRequest) (tenant.Response, error)
	CreateTenant(context.Context, tenant.CreateRequest) (tenant.Response, error)
	ChangeTenantStatus(context.Context, tenant.StatusRequest) (tenant.Response, error)
}
