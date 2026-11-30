package permission

import "grovehub/services/identity/internal/app/constants/feature"

// MatchesTenantRegistration checks code-owned delegation policy and registered
// permission/feature ownership against the tenant's authoritative project.
// Callers must separately establish registration, activation, entitlements,
// module consistency and the actor's grants as appropriate to the operation.
func MatchesTenantRegistration(code Code, featureCode feature.Code, registeredProjectID string, tenantProjectID string) bool {
	if definition, known := Find(code); known {
		return definition.Delegation == TenantDelegable &&
			registeredProjectID == "" &&
			definition.Feature == featureCode &&
			(featureCode == "" || feature.Known(featureCode))
	}

	owner := ProjectCodeOwner(string(code))
	return owner != "" &&
		owner == tenantProjectID &&
		owner == registeredProjectID &&
		ProjectCodeOwner(string(featureCode)) == owner
}
