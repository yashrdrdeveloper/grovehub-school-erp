package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	"strings"

	coredatabase "grovehub/libs/core/database"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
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
	projectmapperimpl "grovehub/services/registry/internal/app/mappers/project/impl"
	tenantmapperimpl "grovehub/services/registry/internal/app/mappers/tenant/impl"
	workloadmapperimpl "grovehub/services/registry/internal/app/mappers/workload/impl"
	capabilityrepo "grovehub/services/registry/internal/app/repository/capability/impl"
	projectrepo "grovehub/services/registry/internal/app/repository/project/impl"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant/impl"
	workloadrepo "grovehub/services/registry/internal/app/repository/workload/impl"
	grantrepo "grovehub/services/registry/internal/app/repository/workloadgrant/impl"
	keyrepo "grovehub/services/registry/internal/app/repository/workloadkey/impl"
	"grovehub/services/registry/internal/app/routes"
	authorizationservice "grovehub/services/registry/internal/app/services/authorization/impl"
	authorizationreadmodel "grovehub/services/registry/internal/app/services/authorization/readmodel/impl"
	capabilitycontract "grovehub/services/registry/internal/app/services/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability/impl"
	projectservice "grovehub/services/registry/internal/app/services/project/impl"
	tenantservice "grovehub/services/registry/internal/app/services/tenant/impl"
	workloadservice "grovehub/services/registry/internal/app/services/workload/impl"
	projectvalidator "grovehub/services/registry/internal/app/validators/project/impl"
	tenantvalidator "grovehub/services/registry/internal/app/validators/tenant/impl"
	workloadvalidator "grovehub/services/registry/internal/app/validators/workload/impl"
)

type runtime struct {
	authorization         authorization.Client
	tenantState           session.TenantStateLookup
	capabilityProvisioner capabilitycontract.Service
	projects              projectcontroller.ProjectController
	tenants               tenantcontroller.TenantController
	workloads             workloadcontroller.WorkloadController
	capabilities          capabilitycontroller.CapabilityController
}

func (r *runtime) Authorization() authorization.Client {
	return r.authorization
}

func (r *runtime) TenantStateLookup() session.TenantStateLookup { return r.tenantState }

func (r *runtime) RegisterCapabilities(ctx context.Context, definitions []platformbootstrap.CapabilityDefinition) error {
	if r == nil || r.capabilityProvisioner == nil {
		return errors.New(errorconstants.RegistryCapabilityProvisioningUnavailableMessage)
	}
	return r.capabilityProvisioner.ProvisionBootstrap(ctx, definitions)
}

func (r *runtime) Routes() platformbootstrap.Routes {
	return routes.PlatformRoutes(r.projects, r.tenants, r.workloads, r.capabilities)
}

func (*runtime) Start(context.Context) error { return nil }
func (*runtime) Ready(context.Context) error { return nil }
func (*runtime) Close(context.Context) error { return nil }

func Build(input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	if input.DB == nil || strings.TrimSpace(input.Audience) == "" || strings.TrimSpace(input.Audience) != input.Audience {
		return nil, errors.New(errorconstants.RegistryDatabaseAndDeploymentAudienceRequiredMessage)
	}

	verifier := authorizationservice.NewAuthorizationService(
		authorizationreadmodel.New(input.DB),
		input.Audience,
	)
	projectRepository := projectrepo.NewProjectRepository(input.DB)
	tenantRepository := tenantrepo.NewTenantRepository(input.DB)
	projects := projectservice.NewProjectService(projectRepository, tenantRepository, coredatabase.NewUnitOfWork(input.DB), projectvalidator.NewProjectValidator())
	tenants := tenantservice.NewTenantService(tenantRepository, tenantvalidator.NewTenantValidator())
	workloads := workloadservice.NewWorkloadService(
		workloadrepo.NewWorkloadRepository(input.DB),
		keyrepo.NewKeyRepository(input.DB),
		grantrepo.NewGrantRepository(input.DB),
		workloadvalidator.NewWorkloadValidator(),
	)
	capabilities := capabilityservice.New(capabilityrepo.New(input.DB))

	return &runtime{
		authorization:         verifier,
		tenantState:           authorizationreadmodel.NewTenantStateLookup(input.DB),
		projects:              projectcontrollerimpl.New(projects, verifier, projectmapperimpl.NewProjectMapper()),
		tenants:               tenantcontrollerimpl.New(tenants, verifier, tenantmapperimpl.NewTenantMapper()),
		workloads:             workloadcontrollerimpl.New(workloads, verifier, workloadmapperimpl.NewWorkloadMapper()),
		capabilities:          capabilitycontrollerimpl.New(capabilities, verifier),
		capabilityProvisioner: capabilities,
	}, nil
}
