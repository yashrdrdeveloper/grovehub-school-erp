package routes

import (
	"net/http"

	capability "grovehub/services/registry/internal/app/controller/capability/restricted"
	project "grovehub/services/registry/internal/app/controller/project/restricted"
	tenant "grovehub/services/registry/internal/app/controller/tenant/restricted"
	workload "grovehub/services/registry/internal/app/controller/workload/restricted"
)

// @Routes /registry
func RegisterHTTP(
	mux *http.ServeMux,
	projects project.ProjectController,
	tenants tenant.TenantController,
	workloads workload.WorkloadController,
	capabilities capability.CapabilityController,
) {
	registerRestrictedProjectRoutes(mux, projects)
	registerRestrictedTenantRoutes(mux, tenants)
	registerRestrictedWorkloadRoutes(mux, workloads)
	registerRestrictedCapabilityRoutes(mux, capabilities)
}
