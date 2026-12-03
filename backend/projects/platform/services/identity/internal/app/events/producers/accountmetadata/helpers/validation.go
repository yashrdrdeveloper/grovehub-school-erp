package helpers

import (
	"reflect"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
)

func ValidTransition(tenantID string, before entity.Account, after entity.Account) bool {
	if !sameOwner(tenantID, before, after) || !nextVersion(before, after) || after.Username == nil || reflect.DeepEqual(before.Username, after.Username) {
		return false
	}
	// Metadata changes must not change the projected identity or authority.
	expected := before
	expected.Username = after.Username
	expected.Version = after.Version
	expected.UpdatedAt = after.UpdatedAt
	expected.SearchDetails = after.SearchDetails
	if !reflect.DeepEqual(expected, after) {
		return false
	}
	return true
}

func sameOwner(tenantID string, before entity.Account, after entity.Account) bool {
	return before.TenantID != nil && after.TenantID != nil && utils.IsEqual(*before.TenantID, tenantID) && utils.IsEqual(*after.TenantID, tenantID) && utils.IsNotEmpty(before.AccountID) && utils.IsEqual(before.AccountID, after.AccountID)
}

func nextVersion(before entity.Account, after entity.Account) bool {
	return before.Version >= 1 && after.Version > before.Version && after.Version-before.Version == 1 && !after.UpdatedAt.IsZero()
}
