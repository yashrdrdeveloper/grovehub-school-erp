package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalpolicyreceipt"
	"grovehub/services/identity/internal/app/repository/approvalpolicyreceipt/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ approvalpolicyreceipt.Repository = (*Repository)(nil)

func New(db *gorm.DB) approvalpolicyreceipt.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, receipt entity.ApprovalPolicyReceipt) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Create, receipt.ReceiptID, receipt.TenantID, receipt.OperatorID, receipt.AuthorID, receipt.InputSHA256, string(receipt.Result)).Error
}

func (repository *Repository) LatestByTenant(ctx context.Context, tenantID string) (entity.ApprovalPolicyReceipt, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.ApprovalPolicyReceipt{}, database.ErrMissingDatabase
	}
	var receipt entity.ApprovalPolicyReceipt
	result := database.TransactionDB(ctx, repository.db).Raw(query.LatestByTenant, tenantID).Scan(&receipt)
	if result.Error != nil {
		return entity.ApprovalPolicyReceipt{}, result.Error
	}
	if result.RowsAffected != 1 {
		return entity.ApprovalPolicyReceipt{}, approvalpolicyreceipt.ErrNotFound
	}
	return receipt, nil
}
