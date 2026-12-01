package helpers

import (
	"reflect"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
)

func ValidTransition(tenantID string, before entity.Account, after entity.Account) bool {
	if before.TenantID == nil || after.TenantID == nil || utils.IsNotEqual(*before.TenantID, tenantID) || utils.IsNotEqual(*after.TenantID, tenantID) || utils.IsEmpty(before.AccountID) || utils.IsNotEqual(before.AccountID, after.AccountID) || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || after.UpdatedAt.IsZero() || after.Username == nil || reflect.DeepEqual(before.Username, after.Username) {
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
