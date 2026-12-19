package impl

import (
	"context"
	"net/http"
	"strings"

	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/client/registry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/adapters/integration/registry/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/bootstrap/constants"
	registryclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/client/registry/impl"
	projectcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/project/restricted"
	projectcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/project/restricted/impl"
	tenantcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/tenant/restricted"
	tenantcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/tenant/restricted/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/routes"
	projectserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/project/impl"
	tenantserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services/registry/tenant/impl"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type runtime struct {
	projectController projectcontroller.ProjectController
	tenantController  tenantcontroller.TenantController
	client            registryclient.Client
	verifier          coregateway.WorkloadVerifier
}

var _ bootstrap.Runtime = (*runtime)(nil)

func Build(ctx context.Context, dependencies bootstrap.Dependencies) (bootstrap.Runtime, error) {
	if ctx == nil {
		return nil, platformbootstrap.ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	projectID := strings.TrimSpace(dependencies.ProjectID)
	if projectID == "" {
		return nil, constants.ErrProjectIDRequired
	}
	if dependencies.Integration == nil {
		return nil, constants.ErrIntegrationClientRequired
	}
	if dependencies.WorkloadVerifier == nil {
		return nil, constants.ErrWorkloadVerifierRequired
	}

	adapter := impl.New(dependencies.Integration)
	projectController := projectcontrollerimpl.New(projectserviceimpl.New(adapter, projectID))
	tenantController := tenantcontrollerimpl.New(tenantserviceimpl.New(adapter, projectID))
	registered := routes.PlatformRoutes(routes.Controllers{Project: projectController, Tenant: tenantController})
	mux := http.NewServeMux()
	for _, route := range registered {
		mux.Handle(route.Pattern, route.Handler)
	}

	return &runtime{
		projectController: projectController,
		tenantController:  tenantController,
		client:            registryclientimpl.New(mux),
		verifier:          dependencies.WorkloadVerifier,
	}, nil
}

func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
