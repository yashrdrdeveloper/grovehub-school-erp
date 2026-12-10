package impl

import (
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/capability"
	"grovehub/services/registry/client/project"
	"grovehub/services/registry/client/tenant"
	"grovehub/services/registry/client/workload"
	capabilityimpl "grovehub/services/registry/internal/app/client/capability/impl"
	projectimpl "grovehub/services/registry/internal/app/client/project/impl"
	tenantimpl "grovehub/services/registry/internal/app/client/tenant/impl"
	workloadimpl "grovehub/services/registry/internal/app/client/workload/impl"
	authorizationreadmodel "grovehub/services/registry/internal/app/services/authorization/readmodel/impl"
)

func NewProjectClient(handler http.Handler) project.Client {
	return projectimpl.NewProjectClient(handler)
}

func NewCapabilityClient(handler http.Handler) capability.Client {
	return capabilityimpl.NewCapabilityClient(handler)
}

func NewTenantClient(handler http.Handler) tenant.Client {
	return tenantimpl.NewTenantClient(handler)
}

func NewWorkloadClient(handler http.Handler) workload.Client {
	return workloadimpl.NewWorkloadClient(handler)
}

func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	return authorizationreadmodel.NewTenantStateLookup(db)
}
