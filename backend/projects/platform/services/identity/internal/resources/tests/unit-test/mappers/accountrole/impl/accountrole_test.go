package impl_test

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"
	"testing"

	"grovehub/services/identity/internal/app/mappers/accountrole/impl"
	"grovehub/services/identity/internal/app/repository/accountrole"
)

func TestAssignmentProjection(t *testing.T) {
	input := accountrole.Assignment{AccountID: "account", Status: domainconstants.Active, Version: 7, PrimaryRoleID: "primary", SecondaryRoleIDs: []string{"secondary-a", "secondary-b"}}
	got := impl.New().ToAssignment(input)
	if got.AccountID != input.AccountID || got.Status != input.Status || got.Version != input.Version || got.PrimaryRoleID != input.PrimaryRoleID || !slices.Equal(got.SecondaryRoleIDs, input.SecondaryRoleIDs) {
		t.Fatalf("assignment projection lost fields: %+v", got)
	}
}
