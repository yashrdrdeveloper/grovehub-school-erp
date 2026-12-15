package impl

import (
	project "grovehub/services/registry/internal/app/mappers/project"
	projectimpl "grovehub/services/registry/internal/app/mappers/project/impl"
	tenant "grovehub/services/registry/internal/app/mappers/tenant"
	tenantimpl "grovehub/services/registry/internal/app/mappers/tenant/impl"
	workload "grovehub/services/registry/internal/app/mappers/workload"
	workloadimpl "grovehub/services/registry/internal/app/mappers/workload/impl"
)

type mappers struct {
	project  project.Mapper
	tenant   tenant.Mapper
	workload workload.Mapper
}

func newMappers() mappers {
	return mappers{project: projectimpl.NewProjectMapper(), tenant: tenantimpl.NewTenantMapper(), workload: workloadimpl.NewWorkloadMapper()}
}
