package impl

import (
	capability "grovehub/services/registry/internal/app/controller/capability/restricted"
	capabilityimpl "grovehub/services/registry/internal/app/controller/capability/restricted/impl"
	project "grovehub/services/registry/internal/app/controller/project/restricted"
	projectimpl "grovehub/services/registry/internal/app/controller/project/restricted/impl"
	tenant "grovehub/services/registry/internal/app/controller/tenant/restricted"
	tenantimpl "grovehub/services/registry/internal/app/controller/tenant/restricted/impl"
	workload "grovehub/services/registry/internal/app/controller/workload/restricted"
	workloadimpl "grovehub/services/registry/internal/app/controller/workload/restricted/impl"
)

type controllers struct {
	projects     project.ProjectController
	tenants      tenant.TenantController
	workloads    workload.WorkloadController
	capabilities capability.CapabilityController
}

func newControllers(s services, m mappers) controllers {
	return controllers{projects: projectimpl.New(s.projects, s.authorization, m.project), tenants: tenantimpl.New(s.tenants, s.authorization, m.tenant), workloads: workloadimpl.New(s.workloads, s.authorization, m.workload), capabilities: capabilityimpl.New(s.capabilities, s.authorization)}
}
