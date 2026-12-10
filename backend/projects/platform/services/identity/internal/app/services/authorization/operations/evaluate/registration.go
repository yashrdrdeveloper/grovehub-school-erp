package evaluate

import (
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// registeredAndEntitled requires a live project-owned registration and feature entitlement.
func registeredAndEntitled(requested authconstants.PermissionCode, snapshot authorizationrepo.Snapshot) bool {
	state, registered := snapshot.Permissions[requested]
	if !registered || !state.Active {
		return false
	}
	if !authhelpers.MatchesTenantRegistration(requested, state.Feature, state.ProjectID, snapshot.ProjectID) {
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
