package impl

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/services/security"

	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
	"grovehub/services/foundation/internal/app/routes"
)

type runtime struct {
	controller    restricted.PersonController
	client        foundationclient.Client
	routeVerifier security.WorkloadVerifier
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (service *runtime) Routes() platformbootstrap.Routes {
	registered := routes.PlatformRoutes(controllerimpl.Restrict(service.controller))
	for index := range registered {
		if registered[index].Policy.RequireWorkload {
			registered[index].WorkloadVerifier = service.routeVerifier.VerifyWorkload
		}
	}
	return registered
}

func (service *runtime) Client() foundationclient.Client {
	return service.client
}

func (service *runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return workers.Err()
}
func (service *runtime) Ready(context.Context) error { return nil }

// Infrastructure owns delivery; Foundation has no workers to stop.
func (service *runtime) Close(context.Context) error { return nil }
