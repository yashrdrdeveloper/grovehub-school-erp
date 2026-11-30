package impl

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	coredatabase "grovehub/libs/core/database"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/activity"
	queries "grovehub/services/audit/internal/app/repository/activity/constants/query"
	searchconfig "grovehub/services/audit/internal/app/repository/activity/helpers/search"
)

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) activity.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Insert(ctx context.Context, entry entity.Activity) error {
	if utils.ValidateUUID(entry.ProjectID) != nil || entry.TenantID == "" {
		return activity.ErrConflict
	}
	return coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, repository.db)
		entry.IngestedAt = time.Now().UTC()
		result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			var matches []entity.Activity
			if err := db.Where(queries.FindIdentity, entry.ProjectID, entry.AuditID, entry.SourceEventID).Limit(2).Find(&matches).Error; err != nil {
				return err
			}
			if len(matches) != 1 || matches[0].TenantID != entry.TenantID || matches[0].AuditID != entry.AuditID || matches[0].SemanticHash != entry.SemanticHash {
				return activity.ErrConflict
			}
		}
		// Reserve every observed source ID, including logically equivalent
		// events with a different envelope ID, in the same transaction.
		if err := db.Exec(queries.InsertEventReceipt, entry.ProjectID, entry.TenantID, entry.SourceEventID, entry.AuditID).Error; err != nil {
			return err
		}
		var receipt entity.EventReceipt
		if err := db.Table(queries.EventReceiptTable).Select(queries.EventReceiptColumns).Where(queries.FindEventReceipt, entry.ProjectID, entry.SourceEventID).Take(&receipt).Error; err != nil {
			return err
		}
		if receipt.AuditID != entry.AuditID || receipt.TenantID != entry.TenantID {
			return activity.ErrConflict
		}
		return nil
	})
}

// Tenant and self-visibility predicates must be attached before shared search.
// Do not expose an unscoped generated repository method.
func (repository *Repository) Search(ctx context.Context, projectID string, tenantID string, selfAccountID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Activity], error) {
	if utils.ValidateUUID(projectID) != nil || tenantID == "" {
		return coresearch.QueryResult[entity.Activity]{}, coresearch.ErrInvalidQuery
	}
	db := repository.db.WithContext(ctx).Table(queries.ActivitySearchTable).Where(queries.TenantScope, projectID, tenantID)
	if selfAccountID != "" {
		db = db.Where(queries.SelfScope, selfAccountID, selfAccountID)
	}
	return coresearch.Execute[string, entity.Activity](db, query, searchconfig.Config)
}
