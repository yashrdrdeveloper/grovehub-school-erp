package impl

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	activitycontroller "grovehub/services/audit/internal/app/controller/activity/protected/impl"
	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	"grovehub/services/audit/internal/app/routes"
	activityservice "grovehub/services/audit/internal/app/services/activity"
	projectservice "grovehub/services/audit/internal/app/services/projectactivity/impl"
	receiptservice "grovehub/services/audit/internal/app/services/receipt/impl"
)

func newActivityController(service activityservice.Service) protected.ActivityController {
	return activitycontroller.New(service)
}

// RegisterHTTP composes protected and independently authorized restricted routes.
// The audit database must already be migrated; runtime never creates tables.
func RegisterHTTP(mux, ownedMux *http.ServeMux, runtime bootstrap.Runtime, db *gorm.DB, verifier authorization.Verifier) error {
	if utils.IsNull(mux) || utils.IsNull(ownedMux) || mux == ownedMux || utils.IsNull(runtime) || !helpers.ValidDatabase(db) || utils.IsNull(verifier) {
		return errors.New(constants.ScopedDependenciesRequired)
	}
	repositories := newRestrictedRepositories(db)
	for _, check := range []func() error{repositories.receipt.Check, repositories.projectActivity.Check} {
		if err := check(); err != nil {
			return err
		}
	}

	controllers := newRestrictedControllers(repositories, verifier)
	runtime.RegisterHTTP(mux)
	routes.RegisterHTTP(mux, controllers)
	routes.RegisterHTTP(ownedMux, controllers)
	return nil
}

func newRestrictedControllers(repositories restrictedRepositories, verifier authorization.Verifier) routes.Controllers {
	return routes.Controllers{
		ProjectActivity: projectcontroller.New(projectservice.New(repositories.projectActivity), verifier),
		Receipt:         receiptcontroller.New(receiptservice.New(repositories.receipt), verifier),
	}
}
