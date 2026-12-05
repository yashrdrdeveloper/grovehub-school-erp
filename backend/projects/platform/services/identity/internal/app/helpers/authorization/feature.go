package authorization

import (
	"grovehub/libs/core/utils"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

func FeatureCatalog() []authconstants.FeatureDefinition {
	return []authconstants.FeatureDefinition{
		{Code: authconstants.AccountManagement, Name: "Account management", Module: authconstants.IdentityModule},
		{Code: authconstants.RoleManagement, Name: "Role management", Module: authconstants.IdentityModule},
		{Code: authconstants.AuditManagement, Name: "Audit management", Module: authconstants.IdentityModule},
	}
}

func FindFeature(code authconstants.FeatureCode) (authconstants.FeatureDefinition, bool) {
	for _, item := range FeatureCatalog() {
		if utils.IsEqual(item.Code, code) {
			return item, true
		}
	}
	return authconstants.FeatureDefinition{}, false
}

func IsKnownFeature(code authconstants.FeatureCode) bool {
	_, known := FindFeature(code)
	return known
}
