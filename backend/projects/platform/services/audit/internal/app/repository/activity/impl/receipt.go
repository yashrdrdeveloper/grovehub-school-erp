package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/activity"
	queries "grovehub/services/audit/internal/app/repository/activity/constants/query"
)

// reserveReceipt reserves every source event ID in the activity transaction.
func (repository *Repository) reserveReceipt(db *gorm.DB, entry entity.Activity) error {
	if err := db.Exec(queries.InsertEventReceipt, entry.ProjectID, entry.TenantID, entry.SourceEventID, entry.AuditID).Error; err != nil {
		return err
	}

	var receipt entity.EventReceipt
	if err := db.Table(queries.EventReceiptTable).Select(queries.EventReceiptColumns).
		Where(queries.FindEventReceipt, entry.ProjectID, entry.SourceEventID).Take(&receipt).Error; err != nil {
		return err
	}
	if receipt.AuditID != entry.AuditID || receipt.TenantID != entry.TenantID {
		return activity.ErrConflict
	}
	return nil
}
