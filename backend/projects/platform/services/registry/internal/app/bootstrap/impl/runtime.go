package impl

import (
	"context"
	"errors"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	capabilitycontroller "grovehub/services/registry/internal/app/controller/capability/restricted"
	projectcontroller "grovehub/services/registry/internal/app/controller/project/restricted"
	tenantcontroller "grovehub/services/registry/internal/app/controller/tenant/restricted"
	workloadcontroller "grovehub/services/registry/internal/app/controller/workload/restricted"
	"grovehub/services/registry/internal/app/routes"
	capabilitycontract "grovehub/services/registry/internal/app/services/capability"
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
	return routes.WithWorkloadVerifier(
		routes.PlatformRoutes(r.projects, r.tenants, r.workloads, r.capabilities),
		r.authorization,
	)
}

func (*runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return workers.Err()
}
func (*runtime) Ready(context.Context) error { return nil }
func (*runtime) Close(context.Context) error { return nil }
