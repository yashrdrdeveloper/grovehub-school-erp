package validator_test

import (
	"reflect"
	"testing"

	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/validators/account/helpers"
)

func TestRoleAssignment(t *testing.T) {
	result, err := helpers.NormalizeRoleAssignment(accountdto.RoleAssignment{
		PrimaryRoleID:    "11111111-1111-4111-8111-111111111111",
		SecondaryRoleIDs: []string{"33333333-3333-4333-8333-333333333333", "22222222-2222-4222-8222-222222222222"},
	})
	if err != nil || !reflect.DeepEqual(result.SecondaryRoleIDs, []string{"22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"}) {
		t.Fatalf("unexpected normalized assignment: %+v, %v", result, err)
	}
	for _, input := range []accountdto.RoleAssignment{
		{PrimaryRoleID: ""},
		{PrimaryRoleID: "UNKNOWN"},
		{PrimaryRoleID: "11111111-1111-4111-8111-111111111111", SecondaryRoleIDs: []string{"11111111-1111-4111-8111-111111111111"}},
		{PrimaryRoleID: "11111111-1111-4111-8111-111111111111", SecondaryRoleIDs: []string{"33333333-3333-4333-8333-333333333333", "33333333-3333-4333-8333-333333333333"}},
		{PrimaryRoleID: "11111111-1111-4111-8111-111111111111", SecondaryRoleIDs: []string{"UNKNOWN"}},
	} {
		if _, err := helpers.NormalizeRoleAssignment(input); err == nil {
			t.Errorf("invalid assignment accepted: %+v", input)
		}
	}
}
