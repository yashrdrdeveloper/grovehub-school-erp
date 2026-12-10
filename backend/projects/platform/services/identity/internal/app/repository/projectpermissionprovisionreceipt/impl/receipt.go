package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/projectpermissionprovisionreceipt"
	"grovehub/services/identity/internal/app/repository/projectpermissionprovisionreceipt/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ projectpermissionprovisionreceipt.Repository = (*Repository)(nil)

func New(db *gorm.DB) projectpermissionprovisionreceipt.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, receipt entity.ProjectPermissionProvisionReceipt) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.Create, receipt.TenantID, receipt.ProjectID, receipt.PermissionID, receipt.AccountID, receipt.RoleID, receipt.WorkloadID, receipt.AccountVersion, receipt.TenantGeneration)
	return result.RowsAffected == 1, result.Error
}
