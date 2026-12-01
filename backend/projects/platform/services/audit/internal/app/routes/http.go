package routes

import (
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/routes/constants"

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
	registrations := map[constants.RouteGroup]func(){
		constants.Activity:        registration(mux, controllers.Activity, registerProtectedActivityRoutes),
		constants.ProjectActivity: registration(mux, controllers.ProjectActivity, registerRestrictedProjectActivityRoutes),
		constants.Receipt:         registration(mux, controllers.Receipt, registerRestrictedReceiptRoutes),
	}

	for _, group := range []constants.RouteGroup{constants.Activity, constants.ProjectActivity, constants.Receipt} {
		register := registrations[group]
		if utils.IsNotNull(register) {
			register()
		}
	}
}

func registration[T any](mux *http.ServeMux, controller T, register func(*http.ServeMux, T)) func() {
	if utils.IsNull(controller) {
		return nil
	}

	return func() {
		register(mux, controller)
	}
}
