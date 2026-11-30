package routes

import (
	"net/http"

	protected "grovehub/services/audit/internal/app/controller/activity/protected"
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
func RegisterHTTP(mux *http.ServeMux, controllers Controllers) {
	if controllers.Activity != nil {
		registerProtectedActivityRoutes(mux, controllers.Activity)
	}
	if controllers.ProjectActivity != nil {
		registerRestrictedProjectActivityRoutes(mux, controllers.ProjectActivity)
	}
	if controllers.Receipt != nil {
		registerRestrictedReceiptRoutes(mux, controllers.Receipt)
	}
}
