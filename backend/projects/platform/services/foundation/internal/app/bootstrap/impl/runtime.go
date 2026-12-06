package impl

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
	controllerimpl "grovehub/services/foundation/internal/app/controller/person/restricted/impl"
	"grovehub/services/foundation/internal/app/routes"
)

type runtime struct {
	controller restricted.PersonController
	client     foundationclient.Client
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (service *runtime) Routes() platformbootstrap.Routes {
	return routes.PlatformRoutes(controllerimpl.Restrict(service.controller))
}

func (service *runtime) Client() foundationclient.Client {
	return service.client
}

func (service *runtime) Start(context.Context) error { return nil }
func (service *runtime) Ready(context.Context) error { return nil }

// Infrastructure owns delivery; Foundation has no workers to stop.
func (service *runtime) Close(context.Context) error { return nil }
