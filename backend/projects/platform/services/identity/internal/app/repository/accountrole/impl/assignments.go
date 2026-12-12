package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/accountrole"
	constants "grovehub/services/identity/internal/app/repository/accountrole/constants"
	queries "grovehub/services/identity/internal/app/repository/accountrole/constants/query"
)

var _ accountrole.AssignmentWriter = (*Repository)(nil)

func (repository *Repository) CountByTenant(ctx context.Context, tenantID string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var count int64
	err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.CountByTenant, tenantID).Scan(&count).Error
	return count, err
}

func (repository *Repository) CountForAccount(ctx context.Context, tenantID, accountID string) (accountrole.AssignmentCounts, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return accountrole.AssignmentCounts{}, coredatabase.ErrMissingDatabase
	}
	var counts accountrole.AssignmentCounts
	err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.CountForAccount, tenantID, accountID).Scan(&counts).Error
	return counts, err
}

func (repository *Repository) CountForRole(ctx context.Context, tenantID, roleID string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var count int64
	err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.CountForRole, tenantID, roleID).Scan(&count).Error
	return count, err
}

func (repository *Repository) CountAdministrators(ctx context.Context, tenantID, featureCode string, permissionCodes []string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, coredatabase.ErrMissingDatabase
	}
	var count int64
	err := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.CountAdministrators, tenantID, featureCode, permissionCodes, len(permissionCodes)).Scan(&count).Error
	return count, err
}

func (repository *Repository) ReplaceAssignments(ctx context.Context, tenantID, accountID, actorID, primaryRoleID string, secondaryRoleIDs []string) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return coredatabase.ErrMissingDatabase
	}
	db := coredatabase.TransactionDB(ctx, repository.db)
	if err := db.Exec(queries.DeleteAssignments, tenantID, accountID).Error; err != nil {
		return err
	}
	if err := db.Exec(queries.InsertAssignment, tenantID, accountID, primaryRoleID, constants.PrimaryAssignment, actorID).Error; err != nil {
		return err
	}
	for _, id := range secondaryRoleIDs {
		if err := db.Exec(queries.InsertAssignment, tenantID, accountID, id, constants.SecondaryAssignment, actorID).Error; err != nil {
			return err
		}
	}
	return nil
}
