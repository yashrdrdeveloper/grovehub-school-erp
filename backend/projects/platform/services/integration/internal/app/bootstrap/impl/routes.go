package impl

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/integration/internal/app/routes"
)

func (module *runtime) Routes() platformbootstrap.Routes {
	return routes.WithAliases(routes.PlatformRoutes(module.connectionPublic, module.connectionProtected, module.providerPublic, module.webhookRestricted, module.mailRestricted), module.routeVerifier.VerifyRouteWorkload)
}
