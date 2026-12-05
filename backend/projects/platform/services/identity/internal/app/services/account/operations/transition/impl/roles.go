package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/lifecycle"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

func (operation *Normalized) checkRoles(ctx context.Context, tenantID string, current entity.Account, next entity.AccountStatus, effective []permission.Code) error {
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
	} else if utils.IsEqual(next, entity.Active) || utils.IsNotEmpty(ids) {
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
		if utils.IsEqual(next, entity.Active) && (utils.IsNotEqual(candidate.Status, entity.RoleActive) || utils.IsEmpty(candidate.Codes)) {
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

func transitionPermission(action string) (permission.Code, bool) {
	switch action {
	case lifecycle.Suspend:
		return permission.AccountSuspend, true
	case lifecycle.Activate:
		return permission.AccountActivate, true
	case lifecycle.Deactivate:
		return permission.AccountDeactivate, true
	default:
		return "", false
	}
}

func eventOperation(status entity.AccountStatus) string {
	if utils.IsEqual(status, entity.Active) {
		return lifecycle.ActivatedEvent
	}
	return string(status)
}
