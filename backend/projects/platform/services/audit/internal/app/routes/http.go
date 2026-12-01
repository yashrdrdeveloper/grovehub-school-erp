package routes

import (
	"net/http"

	"grovehub/libs/core/utils"
	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	projectactivity "grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	receipt "grovehub/services/audit/internal/app/controller/receipt/restricted"
	"grovehub/services/audit/internal/app/routes/constants"
	"grovehub/services/audit/internal/app/routes/helpers"
)

// Controllers selects the route groups belonging to the supplied mux.
type Controllers struct {
	Activity        protected.ActivityController
	ProjectActivity projectactivity.ProjectActivityController
	Receipt         receipt.ReceiptController
}

// @Routes /audit
func RegisterHTTP(mux *http.ServeMux, controllers Controllers) {
	registrations := map[constants.RouteGroup]func(){
		constants.Activity:        helpers.Registration(mux, controllers.Activity, registerProtectedActivityRoutes),
		constants.ProjectActivity: helpers.Registration(mux, controllers.ProjectActivity, registerRestrictedProjectActivityRoutes),
		constants.Receipt:         helpers.Registration(mux, controllers.Receipt, registerRestrictedReceiptRoutes),
	}

	order := []constants.RouteGroup{
		constants.Activity,
		constants.ProjectActivity,
		constants.Receipt,
	}

	for _, group := range order {
		register := registrations[group]
		if utils.IsNotNull(register) {
			register()
		}
	}
}
