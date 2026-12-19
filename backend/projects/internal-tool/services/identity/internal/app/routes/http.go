package routes

import (
	account "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/account/protected"
	projectcatalog "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/controller/identity/projectcatalog/restricted"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Controllers struct {
	Account        account.AccountController
	ProjectCatalog projectcatalog.ProjectCatalogController
}

// @Routes /
func PlatformRoutes(controllers Controllers) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeProtectedAccountRoutes(controllers.Account)...)
	result = append(result, describeRestrictedProjectCatalogRoutes(controllers.ProjectCatalog)...)
	return result
}
