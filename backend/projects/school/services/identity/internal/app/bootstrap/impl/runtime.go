package impl

import (
	"context"
	"net/http"

	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/client/identity"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/internal/app/routes"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func (service *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(routes.Controllers{
		Account:        service.accountController,
		Authentication: service.authController,
		ProjectCatalog: service.catalogController,
	})
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = func(ctx context.Context, request *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
				return service.verifier.VerifyWorkload(ctx, request)
			}
		}
	}
	return registered
}

func (service *runtime) Client() identityclient.Client { return service.client }

func (service *runtime) Start(startup, workers context.Context) error {
	if startup == nil || workers == nil {
		return platformbootstrap.ErrContextRequired
	}
	if err := startup.Err(); err != nil {
		return err
	}
	return workers.Err()
}

func (service *runtime) Ready(ctx context.Context) error {
	if ctx == nil {
		return platformbootstrap.ErrContextRequired
	}
	return ctx.Err()
}

func (service *runtime) Close(context.Context) error { return nil }
