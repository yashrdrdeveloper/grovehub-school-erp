package impl

import (
	"context"
	"errors"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	"strings"

	"grovehub/services/registry/internal/app/bootstrap"
)

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if input.DB == nil || strings.TrimSpace(input.Audience) == "" || strings.TrimSpace(input.Audience) != input.Audience {
		return nil, errors.New(errorconstants.RegistryDatabaseAndDeploymentAudienceRequiredMessage)
	}

	repositories := newRepositories(input.DB)
	validators := newValidators()
	mappers := newMappers()
	services := newServices(repositories, validators, input.Audience)
	controllers := newControllers(services, mappers)
	return &runtime{
		authorization: services.authorization, tenantState: repositories.tenantState,
		projects: controllers.projects, tenants: controllers.tenants, workloads: controllers.workloads,
		capabilities: controllers.capabilities, capabilityProvisioner: services.capabilities,
	}, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
