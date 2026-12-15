package impl

import (
	db "grovehub/libs/core/database"
	auth "grovehub/services/registry/internal/app/services/authorization"
	authimpl "grovehub/services/registry/internal/app/services/authorization/impl"
	capability "grovehub/services/registry/internal/app/services/capability"
	capabilityimpl "grovehub/services/registry/internal/app/services/capability/impl"
	project "grovehub/services/registry/internal/app/services/project"
	projectimpl "grovehub/services/registry/internal/app/services/project/impl"
	tenant "grovehub/services/registry/internal/app/services/tenant"
	tenantimpl "grovehub/services/registry/internal/app/services/tenant/impl"
	workload "grovehub/services/registry/internal/app/services/workload"
	workloadimpl "grovehub/services/registry/internal/app/services/workload/impl"
)

type services struct {
	authorization auth.Service
	projects      project.ProjectService
	tenants       tenant.TenantService
	workloads     workload.WorkloadService
	capabilities  capability.Service
}

func newServices(r repositories, v validators, audience string) services {
	return services{authorization: authimpl.NewAuthorizationService(r.authorization, audience),
		projects:     projectimpl.NewProjectService(r.projects, r.tenants, db.NewUnitOfWork(r.db), v.project),
		tenants:      tenantimpl.NewTenantService(r.tenants, v.tenant),
		workloads:    workloadimpl.NewWorkloadService(r.workloads, r.keys, r.grants, v.workload),
		capabilities: capabilityimpl.New(r.capabilities)}
}
