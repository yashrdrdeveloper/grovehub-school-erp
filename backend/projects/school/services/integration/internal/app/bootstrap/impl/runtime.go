package impl

import (
	"context"
	"net/http"

	auditclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/audit"
	identityclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/identity"
	registryclient "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/client/registry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/routes"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
)

func (service *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(routes.Controllers{
		Audit:                  service.controller,
		IdentityAccount:        service.identityAccountController,
		IdentityAuthentication: service.identityAuthController,
		IdentityProjectCatalog: service.identityCatalogController,
		Registry:               service.registryController,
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

func (service *runtime) Client() auditclient.Client            { return service.client }
func (service *runtime) IdentityClient() identityclient.Client { return service.identity }
func (service *runtime) RegistryClient() registryclient.Client { return service.registry }
func (service *runtime) SessionVerifier() platformsession.AccessVerifier {
	return service.sessionVerifier
}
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
