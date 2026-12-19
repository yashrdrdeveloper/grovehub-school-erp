package routes

import (
	project "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/project/restricted"
	tenant "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/controller/registry/tenant/restricted"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Controllers struct {
	Project project.ProjectController
	Tenant  tenant.TenantController
}

// @Routes /
func PlatformRoutes(controllers Controllers) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedProjectRoutes(controllers.Project)...)
	result = append(result, describeRestrictedTenantRoutes(controllers.Tenant)...)
	return result
}
