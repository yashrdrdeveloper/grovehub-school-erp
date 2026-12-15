package impl

import (
	project "grovehub/services/registry/internal/app/validators/project"
	projectimpl "grovehub/services/registry/internal/app/validators/project/impl"
	tenant "grovehub/services/registry/internal/app/validators/tenant"
	tenantimpl "grovehub/services/registry/internal/app/validators/tenant/impl"
	workload "grovehub/services/registry/internal/app/validators/workload"
	workloadimpl "grovehub/services/registry/internal/app/validators/workload/impl"
)

type validators struct {
	project  project.Validator
	tenant   tenant.Validator
	workload workload.Validator
}

func newValidators() validators {
	return validators{project: projectimpl.NewProjectValidator(), tenant: tenantimpl.NewTenantValidator(), workload: workloadimpl.NewWorkloadValidator()}
}
