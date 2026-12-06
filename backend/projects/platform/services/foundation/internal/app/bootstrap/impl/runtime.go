package impl

import (
	"context"
	"net/http"

	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
	"grovehub/services/foundation/internal/app/routes"
)

type runtime struct {
	controller    restricted.PersonController
	client        foundationclient.Client
	authorization authorization.Verifier
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (service *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(controllerimpl.Restrict(service.controller))
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = service.verifyWorkload
		}
	}
	return registered
}

func (service *runtime) verifyWorkload(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
	if policy.TargetScope != string(scope.Platform) || policy.Capability == "" {
		return nil, scope.ErrDenied
	}
	return authorization.AuthorizeHTTP(ctx, request, service.authorization, authorization.HTTPPolicy{
		Target: scope.Target{Level: scope.Platform}, Capability: policy.Capability,
	})
}

func (service *runtime) Client() foundationclient.Client {
	return service.client
}

func (service *runtime) Start(context.Context) error { return nil }
func (service *runtime) Ready(context.Context) error { return nil }

// Infrastructure owns delivery; Foundation has no workers to stop.
func (service *runtime) Close(context.Context) error { return nil }
