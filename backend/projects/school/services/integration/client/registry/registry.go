// Package registry exposes the School Integration Registry capability.
package registry

import (
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/registry"
	implementation "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/client/registry/impl"
	project "grovehub/services/registry/client/project/dto"
	tenant "grovehub/services/registry/client/tenant/dto"
)

type Client = registry.Client

type (
	ProjectGetRequest    = project.GetRequest
	ProjectStatusRequest = project.StatusRequest
	Project              = project.Response
	TenantGetRequest     = tenant.GetRequest
	TenantCreateRequest  = tenant.CreateRequest
	TenantStatusRequest  = tenant.StatusRequest
	Tenant               = tenant.Response
)

var New = implementation.New
