package impl

import (
	"grovehub/libs/platform/session"
	capability "grovehub/services/registry/internal/app/repository/capability"
	capabilityimpl "grovehub/services/registry/internal/app/repository/capability/impl"
	project "grovehub/services/registry/internal/app/repository/project"
	projectimpl "grovehub/services/registry/internal/app/repository/project/impl"
	tenant "grovehub/services/registry/internal/app/repository/tenant"
	tenantimpl "grovehub/services/registry/internal/app/repository/tenant/impl"
	workload "grovehub/services/registry/internal/app/repository/workload"
	workloadimpl "grovehub/services/registry/internal/app/repository/workload/impl"
	grant "grovehub/services/registry/internal/app/repository/workloadgrant"
	grantimpl "grovehub/services/registry/internal/app/repository/workloadgrant/impl"
	key "grovehub/services/registry/internal/app/repository/workloadkey"
	keyimpl "grovehub/services/registry/internal/app/repository/workloadkey/impl"
	reader "grovehub/services/registry/internal/app/services/authorization/readmodel"
	readmodel "grovehub/services/registry/internal/app/transactions/authorization/impl"

	"gorm.io/gorm"
)

type repositories struct {
	db            *gorm.DB
	projects      project.ProjectRepository
	tenants       tenant.TenantRepository
	workloads     workload.WorkloadRepository
	keys          key.KeyRepository
	grants        grant.GrantRepository
	capabilities  capability.Repository
	authorization reader.Reader
	tenantState   session.TenantStateLookup
}

func newRepositories(db *gorm.DB) repositories {
	return repositories{db: db, projects: projectimpl.NewProjectRepository(db), tenants: tenantimpl.NewTenantRepository(db),
		workloads: workloadimpl.NewWorkloadRepository(db), keys: keyimpl.NewKeyRepository(db), grants: grantimpl.NewGrantRepository(db),
		capabilities: capabilityimpl.New(db), authorization: readmodel.New(db), tenantState: readmodel.NewTenantStateLookup(db)}
}
