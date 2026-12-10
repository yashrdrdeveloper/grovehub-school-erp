package eligibility

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// Require validates the normalized role set in a tenant authority transaction.
// The prospective status is used only for pure evaluation, never as a principal.
func Require(ctx context.Context, account entity.Account, assignments accountrole.Repository, snapshots authrepo.Repository) error {
	if utils.IsNull(ctx) || utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) || utils.IsNotEqual(account.Status, domainconstants.PendingSetup) || utils.IsNull(assignments) || utils.IsNull(snapshots) {
		return accountrole.ErrIneligible
	}
	tenant := *account.TenantID
	assignment, err := assignments.Find(ctx, tenant, account.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(assignment.AccountID, account.AccountID) || utils.IsNotEqual(assignment.Version, account.Version) || utils.IsNotEqual(assignment.Status, domainconstants.PendingSetup) || utils.IsEmpty(assignment.PrimaryRoleID) {
		return accountrole.ErrIneligible
	}
	ids := append([]string{assignment.PrimaryRoleID}, assignment.SecondaryRoleIDs...)
	snapshot, err := snapshots.LoadSnapshot(ctx, tenant, account.AccountID)
	if err != nil {
		return err
	}
	if utils.IsNotEqual(snapshot.AccountID, account.AccountID) || utils.IsNotEqual(snapshot.TenantID, tenant) || utils.IsNotEqual(snapshot.Status, domainconstants.PendingSetup) || utils.IsNotEqual(len(snapshot.Roles), len(ids)) {
		return accountrole.ErrIneligible
	}
	snapshot.Status = domainconstants.Active
	seen := make(map[string]bool, len(ids))
	for _, role := range snapshot.Roles {
		if !role.Active || utils.IsNotEqual(role.TenantID, tenant) || seen[role.RoleID] || !slices.Contains(ids, role.RoleID) || utils.IsEmpty(role.Permissions) {
			return accountrole.ErrIneligible
		}
		seen[role.RoleID] = true
		scoped := snapshot
		scoped.Roles = []authrepo.RoleGrant{role}
		for _, code := range role.Permissions {
			if !authhelpers.IsDelegationCandidate(code) || !evaluate.AllowedFor(account.AccountID, tenant, code, scoped) {
				return accountrole.ErrIneligible
			}
		}
	}
	return nil
}
