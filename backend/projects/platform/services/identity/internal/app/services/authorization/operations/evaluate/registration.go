package evaluate

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
)

// registeredAndEntitled requires a live project-owned registration and feature entitlement.
func registeredAndEntitled(requested permission.Code, snapshot authorizationrepo.Snapshot) bool {
	state, registered := snapshot.Permissions[requested]
	if !registered || !state.Active {
		return false
	}
	if !permission.MatchesTenantRegistration(requested, state.Feature, state.ProjectID, snapshot.ProjectID) {
		return false
	}
	if utils.IsNotEmpty(state.Feature) {
		entitlement, enabled := snapshot.Features[state.Feature]
		if !enabled || !entitlement.Active || !entitlement.Enabled {
			return false
		}
	}
	return true
}
