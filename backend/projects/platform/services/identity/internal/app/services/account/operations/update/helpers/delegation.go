package helpers

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

// RequireDelegation verifies authority over every existing role inside the tenant lock.
func RequireDelegation(ctx context.Context, assignments accountrole.Repository, tenantID string, current entity.Account, effective []authconstants.PermissionCode) error {
	assignment, err := assignments.Find(ctx, tenantID, current.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(assignment.Version, current.Version) || utils.IsNotEqual(assignment.Status, current.Status) {
		return repo.ErrVersionConflict
	}
	ids := slices.Clone(assignment.SecondaryRoleIDs)
	if utils.IsNotEmpty(assignment.PrimaryRoleID) {
		ids = append(ids, assignment.PrimaryRoleID)
	} else if utils.IsNotEqual(current.Status, domainconstants.PendingSetup) || utils.IsNotEmpty(ids) {
		return accountrole.ErrIneligible
	}
	candidates, err := assignments.Candidates(ctx, tenantID, ids)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(len(candidates), len(ids)) {
		return accountrole.ErrIneligible
	}
	for _, candidate := range candidates {
		for _, code := range candidate.Codes {
			if !delegation.HoldsEffective(effective, code) {
				return authorization.ErrForbidden
			}
		}
	}
	return nil
}
