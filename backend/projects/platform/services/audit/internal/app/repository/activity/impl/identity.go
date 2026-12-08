package impl

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/activity"
	queries "grovehub/services/audit/internal/app/repository/activity/constants/query"
)

// persistActivity accepts an equivalent logical retry, but never an identity conflict.
func (repository *Repository) persistActivity(db *gorm.DB, entry entity.Activity) error {
	result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 0 {
		return nil
	}

	var matches []entity.Activity
	if err := db.Where(queries.FindIdentity, entry.ProjectID, entry.AuditID, entry.SourceEventID).
		Limit(queries.ConflictIdentityLookupLimit).Find(&matches).Error; err != nil {
		return err
	}
	if len(matches) != 1 || matches[0].TenantID != entry.TenantID ||
		matches[0].AuditID != entry.AuditID || matches[0].SemanticHash != entry.SemanticHash {
		return activity.ErrConflict
	}
	return nil
}
