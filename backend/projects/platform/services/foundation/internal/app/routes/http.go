package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/controller/person/restricted"
)

// @Routes /foundation
// PlatformRoutes returns Foundation's generated HTTP routes and their access metadata.
func PlatformRoutes(personController restricted.PersonController) platformbootstrap.Routes {
	return describeRestrictedPersonRoutes(personController)
}
