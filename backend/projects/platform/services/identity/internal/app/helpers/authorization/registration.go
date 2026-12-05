package authorization

import (
	"grovehub/libs/core/utils"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

// MatchesTenantRegistration checks code-owned delegation policy and registered
// permission/feature ownership against the tenant's authoritative project.
// Callers must separately establish registration, activation, entitlements,
// module consistency and the actor's grants as appropriate to the operation.
func MatchesTenantRegistration(code authconstants.PermissionCode, featureCode authconstants.FeatureCode, registeredProjectID string, tenantProjectID string) bool {
	if definition, known := FindPermission(code); known {
		return utils.IsEqual(definition.Delegation, authconstants.TenantDelegable) &&
			utils.IsEmpty(registeredProjectID) &&
			utils.IsEqual(definition.Feature, featureCode) &&
			(utils.IsEmpty(featureCode) || IsKnownFeature(featureCode))
	}

	owner := ProjectCodeOwner(string(code))
	return utils.IsNotEmpty(owner) &&
		utils.IsEqual(owner, tenantProjectID) &&
		utils.IsEqual(owner, registeredProjectID) &&
		utils.IsEqual(ProjectCodeOwner(string(featureCode)), owner)
}
