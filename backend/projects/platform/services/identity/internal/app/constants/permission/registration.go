package permission

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/feature"
)

// MatchesTenantRegistration checks code-owned delegation policy and registered
// permission/feature ownership against the tenant's authoritative project.
// Callers must separately establish registration, activation, entitlements,
// module consistency and the actor's grants as appropriate to the operation.
func MatchesTenantRegistration(code Code, featureCode feature.Code, registeredProjectID string, tenantProjectID string) bool {
	if definition, known := Find(code); known {
		return utils.IsEqual(definition.Delegation, TenantDelegable) &&
			utils.IsEmpty(registeredProjectID) &&
			utils.IsEqual(definition.Feature, featureCode) &&
			(utils.IsEmpty(featureCode) || feature.Known(featureCode))
	}

	owner := ProjectCodeOwner(string(code))
	return utils.IsNotEmpty(owner) &&
		utils.IsEqual(owner, tenantProjectID) &&
		utils.IsEqual(owner, registeredProjectID) &&
		utils.IsEqual(ProjectCodeOwner(string(featureCode)), owner)
}
