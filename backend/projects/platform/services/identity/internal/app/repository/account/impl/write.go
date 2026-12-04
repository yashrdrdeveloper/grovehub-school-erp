package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/account/constants"
)

func (repository *Repository) Create(ctx context.Context, account entity.Account) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	if err := checkOwner(ctx, account.TenantID); err != nil {
		return err
	}
	// Role assignments are owned exclusively by the account-role repository.
	if account.PrimaryRoleID != nil || (len(account.SecondaryRoleIDs) != 0 && utils.IsNotEqual(string(account.SecondaryRoleIDs), "[]") && utils.IsNotEqual(string(account.SecondaryRoleIDs), "null")) {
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
		Where(constants.UpdateVersionPredicate, account.AccountID, account.TenantID, account.Version-1).
		Updates(map[string]any{
			"username":       account.Username,
			"email":          account.Email,
			"status":         account.Status,
			"version":        account.Version,
			"search_details": account.SearchDetails,
			"updated_at":     account.UpdatedAt,
		})
	if result.Error != nil {
		return mapWriteError(result.Error)
	}
	if result.RowsAffected != 1 {
		return accountrepo.ErrVersionConflict
	}
	return nil
}
