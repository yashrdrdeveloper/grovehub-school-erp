package authorization_test

import (
	"slices"
	"testing"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
)

func TestAdministratorRecoveryCapabilities(t *testing.T) {
	want := []authconstants.PermissionCode{authconstants.RolePermissionManage, authconstants.AccountRoleAssign}
	got := authhelpers.AdministratorRecoveryCapabilities()
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected recovery authority: %v", got)
	}
	got[0] = authconstants.AccountSearch
	if !slices.Equal(authhelpers.AdministratorRecoveryCapabilities(), want) {
		t.Fatal("caller mutated canonical recovery authority")
	}
}
