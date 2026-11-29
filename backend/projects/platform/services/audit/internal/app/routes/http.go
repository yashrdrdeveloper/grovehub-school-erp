package routes

import (
	"net/http"

	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	projectactivity "grovehub/services/audit/internal/app/controller/projectactivity/restricted"
	receipt "grovehub/services/audit/internal/app/controller/receipt/restricted"
)

// @Routes /audit
func RegisterHTTP(mux *http.ServeMux, activityController protected.ActivityController) {
	registerProtectedActivityRoutes(mux, activityController)
}

func RegisterScopedReceiptHTTP(mux *http.ServeMux, controller receipt.ReceiptController) {
	registerRestrictedReceiptRoutes(mux, controller)
}

func RegisterProjectActivityHTTP(mux *http.ServeMux, controller projectactivity.ProjectActivityController) {
	registerRestrictedProjectActivityRoutes(mux, controller)
}
