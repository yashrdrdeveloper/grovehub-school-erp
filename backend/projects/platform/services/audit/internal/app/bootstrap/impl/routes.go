package impl

import (
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	protected "grovehub/services/audit/internal/app/controller/activity/restricted"
	activitycontroller "grovehub/services/audit/internal/app/controller/activity/restricted/impl"
	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	projectmapper "grovehub/services/audit/internal/app/mappers/projectactivity/impl"
	receiptmapper "grovehub/services/audit/internal/app/mappers/receipt/impl"
	"grovehub/services/audit/internal/app/routes"
	activityservice "grovehub/services/audit/internal/app/services/activity"
	projectservice "grovehub/services/audit/internal/app/services/projectactivity/impl"
	receiptservice "grovehub/services/audit/internal/app/services/receipt/impl"
	projectvalidator "grovehub/services/audit/internal/app/validators/projectactivity/impl"
	receiptvalidator "grovehub/services/audit/internal/app/validators/receipt/impl"
)

func newActivityController(service activityservice.Service) protected.ActivityController {
	return activitycontroller.New(service)
}

func newRestrictedControllers(repositories restrictedRepositories, verifier authorization.Verifier) routes.Controllers {
	return routes.Controllers{
		ProjectActivity: projectcontroller.New(projectservice.New(repositories.projectActivity, projectvalidator.New(), projectmapper.NewProjectActivityMapper()), verifier),
		Receipt:         receiptcontroller.New(receiptservice.New(repositories.receipt, receiptvalidator.New(), receiptmapper.NewReceiptMapper()), verifier),
	}
}

func (module *runtime) Routes() platformbootstrap.Routes {
	return routes.WithAliases(routes.PlatformRoutes(module.controllers), module.routeVerifier.VerifyRouteWorkload)
}
