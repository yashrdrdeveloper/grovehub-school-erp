package permission_test

import (
	"slices"
	"testing"

	"grovehub/services/identity/internal/app/constants/permission"
)

func TestAdministratorRecoveryCapabilities(t *testing.T) {
	want := []permission.Code{permission.RolePermissionManage, permission.AccountRoleAssign}
	got := permission.AdministratorRecoveryCapabilities()
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected recovery authority: %v", got)
	}
	got[0] = permission.AccountSearch
	if !slices.Equal(permission.AdministratorRecoveryCapabilities(), want) {
		t.Fatal("caller mutated canonical recovery authority")
	}
}
