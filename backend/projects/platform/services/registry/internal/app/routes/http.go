package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	capability "grovehub/services/registry/internal/app/controller/capability/restricted"
	project "grovehub/services/registry/internal/app/controller/project/restricted"
	tenant "grovehub/services/registry/internal/app/controller/tenant/restricted"
	workload "grovehub/services/registry/internal/app/controller/workload/restricted"
)

// @Routes /registry
// PlatformRoutes returns Registry's generated internal API route set.
func PlatformRoutes(projects project.ProjectController, tenants tenant.TenantController, workloads workload.WorkloadController, capabilities capability.CapabilityController) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedProjectRoutes(projects)...)
	result = append(result, describeRestrictedTenantRoutes(tenants)...)
	result = append(result, describeRestrictedWorkloadRoutes(workloads)...)
	result = append(result, describeRestrictedCapabilityRoutes(capabilities)...)
	return result
}
