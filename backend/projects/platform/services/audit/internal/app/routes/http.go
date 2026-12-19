package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	protected "grovehub/services/audit/internal/app/controller/activity/restricted"
	projectactivity "grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	receipt "grovehub/services/audit/internal/app/controller/receipt/restricted"
)

// Controllers selects the route groups belonging to the supplied mux.
type Controllers struct {
	Activity        protected.ActivityController
	ProjectActivity projectactivity.ProjectActivityController
	Receipt         receipt.ReceiptController
}

// @Routes /audit
// PlatformRoutes returns Audit's generated handler set with route access metadata.
func PlatformRoutes(controllers Controllers) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedActivityRoutes(controllers.Activity)...)
	result = append(result, describeRestrictedProjectActivityRoutes(controllers.ProjectActivity)...)
	result = append(result, describeRestrictedReceiptRoutes(controllers.Receipt)...)
	return result
}
