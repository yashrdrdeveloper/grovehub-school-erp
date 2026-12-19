package routes

import (
	integrationidentity "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/controller/integration/identity/restricted"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Controllers struct {
	Identity integrationidentity.IdentityController
}

// @Routes /
func PlatformRoutes(controllers Controllers) platformbootstrap.Routes {
	return describeRestrictedIdentityRoutes(controllers.Identity)
}
