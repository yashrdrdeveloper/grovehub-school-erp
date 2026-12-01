package impl

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/bootstrap"
	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	activitycontroller "grovehub/services/audit/internal/app/controller/activity/protected/impl"
	activityservice "grovehub/services/audit/internal/app/services/activity"
	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	projectrepo "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	receiptrepo "grovehub/services/audit/internal/app/repository/receipt/impl"
	"grovehub/services/audit/internal/app/routes"
	projectservice "grovehub/services/audit/internal/app/services/projectactivity/impl"
	receiptservice "grovehub/services/audit/internal/app/services/receipt/impl"
	"grovehub/libs/platform/authorization"
)

func newActivityController(service activityservice.Service) protected.ActivityController {
	return activitycontroller.New(service)
}

// RegisterHTTP composes protected and independently authorized restricted routes.
// The audit database must already be migrated; runtime never creates tables.
func RegisterHTTP(mux, ownedMux *http.ServeMux, runtime bootstrap.Runtime, db *gorm.DB, verifier authorization.Verifier) error {
	if mux == nil || ownedMux == nil || mux == ownedMux || runtime == nil || db == nil || db.Config == nil || db.Statement == nil || verifier == nil {
		return errors.New("scoped audit dependencies required")
	}
	receipts := receiptrepo.New(db)
	projects := projectrepo.New(db)
	if err := receipts.Check(); err != nil {
		return err
	}
	if err := projects.Check(); err != nil {
		return err
	}
	controllers := routes.Controllers{
		ProjectActivity: projectcontroller.New(projectservice.New(projects), verifier),
		Receipt:         receiptcontroller.New(receiptservice.New(receipts), verifier),
	}
	runtime.RegisterHTTP(mux)
	routes.RegisterHTTP(mux, controllers)
	routes.RegisterHTTP(ownedMux, controllers)
	return nil
}
