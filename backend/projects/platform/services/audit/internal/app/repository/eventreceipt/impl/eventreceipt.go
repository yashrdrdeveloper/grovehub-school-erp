package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/eventreceipt"
	query "grovehub/services/audit/internal/app/repository/eventreceipt/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ eventreceipt.Repository = (*Repository)(nil)

func New(db *gorm.DB) eventreceipt.Repository { return &Repository{db: db} }

func (repository *Repository) Create(ctx context.Context, receipt entity.EventReceipt) error {
	if !coredatabase.TransactionActive(ctx) {
		return eventreceipt.ErrTransactionRequired
	}
	if utils.IsInvalidUUID(receipt.ProjectID) || utils.IsInvalidUUID(receipt.SourceEventID) ||
		utils.IsInvalidUUID(receipt.AuditID) || utils.IsEmpty(receipt.TenantID) {
		return eventreceipt.ErrConflict
	}
	db := coredatabase.TransactionDB(ctx, repository.db)
	if err := db.Exec(query.Insert, receipt.ProjectID, receipt.TenantID, receipt.SourceEventID, receipt.AuditID).Error; err != nil {
		return err
	}
	var existing entity.EventReceipt
	if err := db.Raw(query.Find, receipt.ProjectID, receipt.SourceEventID).Scan(&existing).Error; err != nil {
		return err
	}
	if existing.AuditID != receipt.AuditID || existing.TenantID != receipt.TenantID {
		return eventreceipt.ErrConflict
	}
	return nil
}

func (repository *Repository) Check(ctx context.Context) error {
	return repository.db.WithContext(ctx).Exec(query.Check).Error
}
