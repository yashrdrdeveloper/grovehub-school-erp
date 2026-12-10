package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	coredatabase "grovehub/libs/core/database"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"grovehub/services/integration/internal/app/entity"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	queries "grovehub/services/integration/internal/app/repository/connection/constants/query"
	"time"
)

func (r *ConnectionRepository) Create(ctx context.Context, c entity.Connection) error {
	return coredatabase.TransactionDB(ctx, r.db).Create(&c).Error
}

func (r *ConnectionRepository) Disconnect(ctx context.Context, tenantID string, id string) (entity.Connection, bool, error) {
	var entry entity.Connection
	changed := false
	err := coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, r.db)
		if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where(queries.TenantConnection, tenantID, id).Take(&entry).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return integrationrepository.ErrConnectionNotFound
			}
			return err
		}
		if entry.Status == domainconstants.Disconnected {
			return nil
		}
		now := time.Now().UTC()
		if err := db.Model(&entity.Connection{}).Where(queries.TenantConnection, tenantID, id).Updates(map[string]any{"status": domainconstants.Disconnected, "credential_ref": nil, "updated_at": now}).Error; err != nil {
			return err
		}
		entry.Status = domainconstants.Disconnected
		entry.CredentialRef = nil
		entry.UpdatedAt = now
		changed = true
		return nil
	})
	if err != nil {
		return entity.Connection{}, false, err
	}
	return entry, changed, nil
}

func (r *ConnectionRepository) Activate(ctx context.Context, connectionID string, provider string, externalID string) error {
	now := time.Now().UTC()
	result := coredatabase.TransactionDB(ctx, r.db).Model(&entity.Connection{}).Where(queries.PendingProviderConnection, connectionID, provider, domainconstants.PendingSetup).Updates(map[string]any{"external_id": externalID, "status": domainconstants.Active, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return integrationrepository.ErrConnectionNotFound
	}
	return nil
}

func (r *ConnectionRepository) UpdateTestSummary(ctx context.Context, connectionID, status string, completedAt time.Time) error {
	return coredatabase.TransactionDB(ctx, r.db).Model(&entity.Connection{}).Where(queries.ConnectionID, connectionID).Updates(map[string]any{"last_tested_at": completedAt, "last_test_status": status, "updated_at": time.Now().UTC()}).Error
}
