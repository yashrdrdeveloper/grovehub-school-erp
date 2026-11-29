package routes

import (
	"net/http"

	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	restricted "grovehub/services/audit/internal/app/controller/operator/restricted"
	receipt "grovehub/services/audit/internal/app/controller/receipt/restricted"
)

// @Routes /audit
func RegisterHTTP(mux *http.ServeMux, activityController protected.ActivityController, operatorController restricted.OperatorController) {
	registerProtectedActivityRoutes(mux, activityController)
	registerRestrictedOperatorRoutes(mux, operatorController)
}

func RegisterScopedReceiptHTTP(mux *http.ServeMux, controller receipt.ReceiptController) {
	registerRestrictedReceiptRoutes(mux, controller)
}
