package impl

import (
	"context"
	"time"
	coredatabase "grovehub/libs/core/database"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/connection/constants"
)

func (r *ConnectionRepository) SaveTest(ctx context.Context, test entity.ConnectionTest) error {
	return coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		entry, err := r.GetByID(tx, test.ConnectionID)
		if err != nil {
			return err
		}
		if err := checkOwner(tx, entry.TenantID, false); err != nil {
			return err
		}
		db := coredatabase.TransactionDB(tx, r.db)
		if err := db.Create(&test).Error; err != nil {
			return err
		}
		if err := db.Model(&entity.Connection{}).Where(constants.LatestTest, test.ConnectionID, test.CompletedAt).Updates(map[string]any{"last_tested_at": test.CompletedAt, "last_test_status": test.Status, "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		return r.recordActivity(tx, entry, "TESTED", test.CompletedAt)
	})
}

func (r *ConnectionRepository) ListTests(ctx context.Context, connectionID string) ([]entity.ConnectionTest, error) {
	entry, err := r.GetByID(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if err := checkOwner(ctx, entry.TenantID, false); err != nil {
		return nil, err
	}
	tests := make([]entity.ConnectionTest, 0)
	err = r.db.WithContext(ctx).Where(constants.RelatedConnection, connectionID).
		Order(constants.TestOrder).Limit(constants.TestListLimit).Find(&tests).Error
	return tests, err
}
