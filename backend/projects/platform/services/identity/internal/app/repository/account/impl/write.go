package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	constants "grovehub/services/identity/internal/app/repository/account/constants"
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
)

func (repository *Repository) Create(ctx context.Context, account entity.Account) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	if err := checkOwner(ctx, account.TenantID); err != nil {
		return err
	}
	// Role assignments are owned exclusively by the account-role repository.
	if utils.IsNotNull(account.PrimaryRoleID) || (len(account.SecondaryRoleIDs) != 0 && utils.IsNotEqual(string(account.SecondaryRoleIDs), "[]") && utils.IsNotEqual(string(account.SecondaryRoleIDs), "null")) {
		return accountrepo.ErrConflict
	}
	return mapWriteError(repository.dbFor(ctx).Create(&account).Error)
}

func (repository *Repository) Update(ctx context.Context, account entity.Account) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	if err := checkOwner(ctx, account.TenantID); err != nil {
		return err
	}
	result := repository.dbFor(ctx).
		Model(&entity.Account{}).
		Where(queries.UpdateVersionPredicate, account.AccountID, account.TenantID, account.Version-constants.VersionPredecessorOffset).
		Updates(map[string]any{
			queries.ColumnUsername:      account.Username,
			queries.ColumnEmail:         account.Email,
			queries.ColumnStatus:        account.Status,
			queries.ColumnVersion:       account.Version,
			queries.ColumnSearchDetails: account.SearchDetails,
			queries.ColumnUpdatedAt:     account.UpdatedAt,
		})
	if result.Error != nil {
		return mapWriteError(result.Error)
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return accountrepo.ErrVersionConflict
	}
	return nil
}
