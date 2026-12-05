package impl

import (
	"errors"
	"net/http"
	"strings"

	"grovehub/services/registry/client/authorization"
	"grovehub/services/registry/internal/app/bootstrap"
	capabilitycontroller "grovehub/services/registry/internal/app/controller/capability/restricted"
	capabilitycontrollerimpl "grovehub/services/registry/internal/app/controller/capability/restricted/impl"
	projectcontroller "grovehub/services/registry/internal/app/controller/project/restricted"
	projectcontrollerimpl "grovehub/services/registry/internal/app/controller/project/restricted/impl"
	tenantcontroller "grovehub/services/registry/internal/app/controller/tenant/restricted"
	tenantcontrollerimpl "grovehub/services/registry/internal/app/controller/tenant/restricted/impl"
	workloadcontroller "grovehub/services/registry/internal/app/controller/workload/restricted"
	workloadcontrollerimpl "grovehub/services/registry/internal/app/controller/workload/restricted/impl"
	authorizationrepo "grovehub/services/registry/internal/app/repository/authorization/impl"
	grantrepo "grovehub/services/registry/internal/app/repository/grant/impl"
	keyrepo "grovehub/services/registry/internal/app/repository/key/impl"
	projectrepo "grovehub/services/registry/internal/app/repository/project/impl"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant/impl"
	workloadrepo "grovehub/services/registry/internal/app/repository/workload/impl"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability/impl"
	"grovehub/services/registry/internal/app/routes"
	authorizationservice "grovehub/services/registry/internal/app/services/authorization/impl"
	projectservice "grovehub/services/registry/internal/app/services/project/impl"
	tenantservice "grovehub/services/registry/internal/app/services/tenant/impl"
	workloadservice "grovehub/services/registry/internal/app/services/workload/impl"
	capabilityservice "grovehub/services/registry/internal/app/services/capability/impl"
)

type runtime struct {
	authorization authorization.Client
	projects      projectcontroller.ProjectController
	tenants       tenantcontroller.TenantController
	workloads     workloadcontroller.WorkloadController
	capabilities  capabilitycontroller.CapabilityController
}

func (r *runtime) Authorization() authorization.Client {
	return r.authorization
}

func (r *runtime) RegisterHTTP(mux *http.ServeMux) {
	routes.RegisterHTTP(mux, r.projects, r.tenants, r.workloads, r.capabilities)
}

func Build(input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	if input.DB == nil || strings.TrimSpace(input.Audience) == "" || strings.TrimSpace(input.Audience) != input.Audience {
		return nil, errors.New("registry database and deployment audience required")
	}

	verifier := authorizationservice.NewAuthorizationService(
		authorizationrepo.NewAuthorizationRepository(input.DB),
		input.Audience,
	)
	projects := projectservice.NewProjectService(projectrepo.NewProjectRepository(input.DB))
	tenants := tenantservice.NewTenantService(tenantrepo.NewTenantRepository(input.DB))
	workloads := workloadservice.NewWorkloadService(
		workloadrepo.NewWorkloadRepository(input.DB),
		keyrepo.NewKeyRepository(input.DB),
		grantrepo.NewGrantRepository(input.DB),
	)
	capabilities := capabilityservice.New(capabilityrepo.New(input.DB))

	return &runtime{
		authorization: verifier,
		projects: projectcontrollerimpl.New(projects, verifier),
		tenants: tenantcontrollerimpl.New(tenants, verifier),
		workloads: workloadcontrollerimpl.New(workloads, verifier),
		capabilities: capabilitycontrollerimpl.New(capabilities, verifier),
	}, nil
}
