package impl

import (
	"reflect"
	"grovehub/services/identity/internal/app/entity"
)

func validTransition(tenantID string, before entity.Account, after entity.Account) bool {
	if before.TenantID == nil || after.TenantID == nil || *before.TenantID != tenantID || *after.TenantID != tenantID || before.AccountID == "" || before.AccountID != after.AccountID || before.Version < 1 || after.Version <= before.Version || after.Version-before.Version != 1 || after.UpdatedAt.IsZero() || after.Username == nil || reflect.DeepEqual(before.Username, after.Username) {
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
