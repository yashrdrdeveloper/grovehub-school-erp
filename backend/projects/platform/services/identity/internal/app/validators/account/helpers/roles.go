package helpers

import (
	"errors"
	"slices"
	"strings"

	"grovehub/services/identity/internal/app/constants/persona"

	roles "grovehub/services/identity/internal/app/constants/role"
	accountdto "grovehub/services/identity/internal/app/dto/account"
)

func NormalizeRoleAssignment(input accountdto.RoleAssignment) (accountdto.RoleAssignment, error) {
	primary := strings.TrimSpace(input.PrimaryRoleID)
	if !roles.IsAssignable(primary) {
		return accountdto.RoleAssignment{}, errors.New("invalid primary role")
	}
	if len(input.SecondaryRoleIDs) >= persona.MaxPerRole {
		return accountdto.RoleAssignment{}, errors.New("invalid secondary roles")
	}
	seen := map[string]bool{primary: true}
	secondary := make([]string, 0, len(input.SecondaryRoleIDs))
	for _, value := range input.SecondaryRoleIDs {
		id := strings.TrimSpace(value)
		if !roles.IsAssignable(id) || seen[id] {
			return accountdto.RoleAssignment{}, errors.New("invalid or duplicate secondary role")
		}
		seen[id] = true
		secondary = append(secondary, id)
	}
	// The secondary role set is order-independent, including in idempotency hashes.
	slices.Sort(secondary)
	return accountdto.RoleAssignment{PrimaryRoleID: primary, SecondaryRoleIDs: secondary}, nil
}
