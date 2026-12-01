package impl

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
)

func (repository *Repository) Create(ctx context.Context, account entity.Account) error {
	if err := checkOwner(ctx, account.TenantID); err != nil {
		return err
	}
	// Role assignments are owned exclusively by the account-role repository.
	if account.PrimaryRoleID != nil || (len(account.SecondaryRoleIDs) != 0 && string(account.SecondaryRoleIDs) != "[]" && string(account.SecondaryRoleIDs) != "null") {
		return accountrepo.ErrConflict
	}
	return mapWriteError(repository.dbFor(ctx).Create(&account).Error)
}

func (repository *Repository) Update(ctx context.Context, account entity.Account) error {
	if err := checkOwner(ctx, account.TenantID); err != nil {
		return err
	}
	result := repository.dbFor(ctx).
		Model(&entity.Account{}).
		Where("account_id = ? AND tenant_id IS NOT DISTINCT FROM ? AND version = ?", account.AccountID, account.TenantID, account.Version-1).
		Updates(map[string]any{
			"username":           account.Username,
			"email":              account.Email,
			"status":             account.Status,
			"version":            account.Version,
			"search_details":     account.SearchDetails,
			"updated_at":         account.UpdatedAt,
		})
	if result.Error != nil {
		return mapWriteError(result.Error)
	}
	if result.RowsAffected != 1 {
		return accountrepo.ErrVersionConflict
	}
	return nil
}
