package impl

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// matchesActor denies stale, inactive, or cross-tenant snapshots.
func matchesActor(snapshot authorizationrepo.Snapshot, actor principal.Principal) bool {
	return utils.IsEqual(snapshot.AccountID, actor.AccountID) &&
		utils.IsEqual(snapshot.TenantID, actor.TenantID) &&
		utils.IsEqual(snapshot.Status, entity.Active)
}
