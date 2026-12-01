package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/entity"
)

// MatchesTarget checks every snapshot, including the old owner on updates.
// A tenantless account is platform-owned; the schema has no project owner
// column that could establish a project-only account.
func MatchesTarget(target scope.Target, old, next *entity.Account) bool {
	if old == nil && next == nil {
		return false
	}
	if old != nil && next != nil && utils.IsNotEqual(old.AccountID, next.AccountID) {
		return false
	}
	for _, account := range []*entity.Account{old, next} {
		if account == nil {
			continue
		}
		if utils.IsEmpty(account.AccountID) {
			return false
		}
		if account.TenantID == nil {
			if target.Level != scope.Platform {
				return false
			}
		} else if target.Level != scope.Tenant || utils.IsNotEqual(*account.TenantID, target.TenantID) {
			return false
		}
	}
	return true
}
