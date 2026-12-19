package impl

import (
	"context"
	"net/http"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/client/identity"
	identityadapterimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/adapters/integration/identity/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/bootstrap/constants"
	identityclientimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/client/identity/impl"
	accountcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/account/protected"
	accountcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/account/protected/impl"
	catalogcontroller "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/projectcatalog/restricted"
	catalogcontrollerimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/projectcatalog/restricted/impl"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/routes"
	accountserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/account/impl"
	catalogserviceimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/projectcatalog/impl"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type runtime struct {
	accountController accountcontroller.AccountController
	catalogController catalogcontroller.ProjectCatalogController
	client            identityclient.Client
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
	if dependencies.Integration == nil {
		return nil, constants.ErrIntegrationClientRequired
	}
	if dependencies.WorkloadVerifier == nil {
		return nil, constants.ErrWorkloadVerifierRequired
	}

	adapter := identityadapterimpl.New(dependencies.Integration)
	accountController := accountcontrollerimpl.New(accountserviceimpl.New(adapter))
	catalogController := catalogcontrollerimpl.New(catalogserviceimpl.New(adapter))
	registered := routes.PlatformRoutes(routes.Controllers{Account: accountController, ProjectCatalog: catalogController})
	mux := http.NewServeMux()
	for _, route := range registered {
		mux.Handle(route.Pattern, route.Handler)
	}

	return &runtime{
		accountController: accountController,
		catalogController: catalogController,
		client:            identityclientimpl.New(mux),
		verifier:          dependencies.WorkloadVerifier,
	}, nil
}

func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
