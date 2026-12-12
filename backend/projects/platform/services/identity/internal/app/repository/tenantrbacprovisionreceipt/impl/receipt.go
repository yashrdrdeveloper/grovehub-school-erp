package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ tenantrbacprovisionreceipt.Repository = (*Repository)(nil)

func New(db *gorm.DB) tenantrbacprovisionreceipt.Repository { return &Repository{db: db} }

func NewReader(db *gorm.DB) tenantrbacprovisionreceipt.Reader { return &Repository{db: db} }

func (repository *Repository) ExistsByTenant(ctx context.Context, tenantID string) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	var exists bool
	err := database.TransactionDB(ctx, repository.db).Raw(query.ExistsByTenant, tenantID).Scan(&exists).Error
	return exists, err
}

func (repository *Repository) TenantIDs(ctx context.Context) ([]string, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, database.ErrMissingDatabase
	}
	var tenantIDs []string
	err := database.TransactionDB(ctx, repository.db).Raw(query.TenantIDs).Scan(&tenantIDs).Error
	return tenantIDs, err
}
func (repository *Repository) Create(ctx context.Context, receipt entity.TenantRBACProvisionReceipt) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Create, receipt.ReceiptID, receipt.TenantID, receipt.OperatorID, receipt.InputSHA256, string(receipt.Result)).Error
}
