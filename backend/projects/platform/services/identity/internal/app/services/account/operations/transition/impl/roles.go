package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	lifecycle "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

func (operation *Normalized) checkRoles(ctx context.Context, tenantID string, current entity.Account, next lifecycle.AccountStatus, effective []authconstants.PermissionCode) error {
	assignment, err := operation.assignments.Find(ctx, tenantID, current.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(assignment.Version, current.Version) {
		return accountrepo.ErrVersionConflict
	}
	ids := slices.Clone(assignment.SecondaryRoleIDs)
	if utils.IsNotEmpty(assignment.PrimaryRoleID) {
		ids = append(ids, assignment.PrimaryRoleID)
	} else if utils.IsEqual(next, lifecycle.Active) || utils.IsNotEmpty(ids) {
		return accountrole.ErrIneligible
	}
	candidates, err := operation.assignments.Candidates(ctx, tenantID, ids)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(len(candidates), len(ids)) {
		return accountrole.ErrIneligible
	}
	seen := make(map[string]bool, len(ids))
	for _, candidate := range candidates {
		if seen[candidate.RoleID] || !slices.Contains(ids, candidate.RoleID) {
			return accountrole.ErrIneligible
		}
		seen[candidate.RoleID] = true
		if utils.IsEqual(next, lifecycle.Active) && (utils.IsNotEqual(candidate.Status, lifecycle.RoleActive) || utils.IsEmpty(candidate.Codes)) {
			return accountrole.ErrIneligible
		}
		for _, code := range candidate.Codes {
			if !delegation.HoldsEffective(effective, code) {
				return authorization.ErrForbidden
			}
		}
	}
	return nil
}

func transitionPermission(action string) (authconstants.PermissionCode, bool) {
	switch action {
	case lifecycle.Suspend:
		return authconstants.AccountSuspend, true
	case lifecycle.Activate:
		return authconstants.AccountActivate, true
	case lifecycle.Deactivate:
		return authconstants.AccountDeactivate, true
	default:
		return "", false
	}
}

func eventOperation(status lifecycle.AccountStatus) string {
	if utils.IsEqual(status, lifecycle.Active) {
		return lifecycle.ActivatedEvent
	}
	return string(status)
}
