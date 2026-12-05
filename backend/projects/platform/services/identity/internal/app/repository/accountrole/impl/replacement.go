package impl

import (
	"context"
	"slices"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/accountrole/constants"
	"grovehub/services/identity/internal/app/repository/accountrole/helpers"
	"grovehub/services/identity/internal/app/repository/authority"
	rolehelpers "grovehub/services/identity/internal/app/repository/role/helpers"
)

type Writer struct {
	db     *gorm.DB
	locker authority.Locker
	reads  accountrole.Repository
}

var _ accountrole.Writer = (*Writer)(nil)

func NewWriter(db *gorm.DB, locker authority.Locker, reads accountrole.Repository) accountrole.Writer {
	return &Writer{db: db, locker: locker, reads: reads}
}

func (writer *Writer) Replace(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error) {
	request, err := helpers.NormalizeReplacement(request)
	if err != nil {
		return accountrole.Assignment{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(writer) || utils.IsNull(writer.db) {
		return accountrole.Assignment{}, coredatabase.ErrMissingDatabase
	}
	if utils.IsNull(writer.locker) || utils.IsNull(writer.reads) {
		return accountrole.Assignment{}, authority.ErrScopeRequired
	}
	var assignment accountrole.Assignment
	err = writer.locker.Run(ctx, request.TenantID, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, writer.db)
		var locked string
		result := db.Raw(constants.LockAccount, request.TenantID, request.AccountID).Scan(&locked)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return accountrole.ErrNotFound
		}
		current, err := writer.reads.Find(tx, request.TenantID, request.AccountID)
		if err != nil {
			return err
		}
		ids := helpers.RoleIDs(current, request)
		var lockedIDs []string
		if err := db.Raw(constants.LockCandidates, request.TenantID, ids).Scan(&lockedIDs).Error; err != nil {
			return err
		}
		if utils.IsNotEqual(len(lockedIDs), len(ids)) {
			return accountrole.ErrNotFound
		}
		candidates, err := writer.reads.Candidates(tx, request.TenantID, ids)
		if err != nil {
			return err
		}
		if err := helpers.ValidateCandidates(current, request, candidates); err != nil {
			return err
		}
		// Recheck project-owned grants under the tenant authority lock before
		// assigning roles; an earlier preview cannot authorize stale grants.
		for _, candidate := range candidates {
			if !helpers.ProposedRole(request, candidate.RoleID) {
				continue
			}
			if _, valid := authhelpers.DelegationSet(candidate.Codes); !valid {
				return accountrole.ErrInvalidAssignment
			}
			dynamic := make([]authconstants.PermissionCode, 0)
			for _, code := range candidate.Codes {
				if !authhelpers.CanDelegateToTenant(code) {
					dynamic = append(dynamic, code)
				}
			}
			if len(dynamic) > 0 {
				if _, err := rolehelpers.ResolveTenantPermissionIDs(tx, db, request.TenantID, dynamic); err != nil {
					return err
				}
			}
		}
		if utils.IsEqual(current.PrimaryRoleID, request.PrimaryRoleID) && slices.Equal(current.SecondaryRoleIDs, request.SecondaryRoleIDs) {
			assignment = current
			return nil
		}
		if err := replaceAssignments(db, request); err != nil {
			return err
		}
		assignment, err = writer.reads.Find(tx, request.TenantID, request.AccountID)
		return err
	})
	if err != nil {
		return accountrole.Assignment{}, err
	}
	return assignment, nil
}
