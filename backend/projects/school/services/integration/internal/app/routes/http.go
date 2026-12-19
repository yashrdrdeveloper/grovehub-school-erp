package routes

import (
	integrationaudit "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/audit/restricted"
	identityaccount "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/account/restricted"
	identityauthentication "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/authentication/restricted"
	identitycatalog "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/identity/projectcatalog/restricted"
	integrationregistry "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/controller/integration/registry/restricted"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Controllers struct {
	Audit                  integrationaudit.IntegrationAuditController
	IdentityAccount        identityaccount.AccountController
	IdentityAuthentication identityauthentication.AuthenticationController
	IdentityProjectCatalog identitycatalog.ProjectCatalogController
	Registry               integrationregistry.RegistryController
}

// @Routes /
// PlatformRoutes returns the Integration routes with internal access metadata.
func PlatformRoutes(controllers Controllers) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedIntegrationAuditRoutes(controllers.Audit)...)
	result = append(result, describeRestrictedAccountRoutes(controllers.IdentityAccount)...)
	result = append(result, describeRestrictedAuthenticationRoutes(controllers.IdentityAuthentication)...)
	result = append(result, describeRestrictedProjectCatalogRoutes(controllers.IdentityProjectCatalog)...)
	result = append(result, describeRestrictedRegistryRoutes(controllers.Registry)...)
	return result
}
