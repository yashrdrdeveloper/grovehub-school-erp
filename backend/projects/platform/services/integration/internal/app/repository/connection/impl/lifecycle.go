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
	"grovehub/services/integration/internal/app/repository/connection/constants"
	"time"
)

func (r *ConnectionRepository) Create(ctx context.Context, c entity.Connection) error {
	if err := checkOwner(ctx, c.TenantID, false); err != nil {
		return err
	}
	return coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		if err := coredatabase.TransactionDB(tx, r.db).Create(&c).Error; err != nil {
			return err
		}
		return r.recordActivity(tx, c, "CREATED", c.CreatedAt)
	})
}

func (r *ConnectionRepository) Disconnect(ctx context.Context, tenantID string, id string) (entity.Connection, error) {
	if err := checkOwner(ctx, tenantID, false); err != nil {
		return entity.Connection{}, err
	}
	var entry entity.Connection
	err := coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, r.db)
		if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Where(constants.TenantConnection, tenantID, id).Take(&entry).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return integrationrepository.ErrConnectionNotFound
			}
			return err
		}
		if entry.Status == domainconstants.Disconnected {
			return nil
		}
		now := time.Now().UTC()
		if err := db.Model(&entity.Connection{}).Where(constants.TenantConnection, tenantID, id).Updates(map[string]any{"status": domainconstants.Disconnected, "credential_ref": nil, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := db.Where(constants.RelatedConnection, id).Delete(&entity.OAuthCredential{}).Error; err != nil {
			return err
		}
		if err := db.Where(constants.RelatedConnection, id).Delete(&entity.OAuthState{}).Error; err != nil {
			return err
		}
		entry.Status = domainconstants.Disconnected
		entry.CredentialRef = nil
		entry.UpdatedAt = now
		return r.recordActivity(tx, entry, "DISCONNECTED", now)
	})
	if err != nil {
		return entity.Connection{}, err
	}
	return entry, nil
}

func (r *ConnectionRepository) Activate(ctx context.Context, connectionID string, provider string, externalID string, ciphertext []byte) error {
	return coredatabase.RunTransaction(ctx, r.db, func(tx context.Context) error {
		entry, err := r.GetByID(tx, connectionID)
		if err != nil {
			return err
		}
		db := coredatabase.TransactionDB(tx, r.db)
		now := time.Now().UTC()
		result := db.Model(&entity.Connection{}).Where(constants.PendingProviderConnection, connectionID, provider, domainconstants.PendingSetup).Updates(map[string]any{"external_id": externalID, "status": domainconstants.Active, "updated_at": now})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return integrationrepository.ErrConnectionNotFound
		}
		if err := db.Create(&entity.OAuthCredential{ConnectionID: connectionID, Ciphertext: ciphertext, UpdatedAt: now}).Error; err != nil {
			return err
		}
		entry.Status = domainconstants.Active
		entry.ExternalID = &externalID
		entry.UpdatedAt = now
		return r.recordActivity(tx, entry, "ACTIVATED", now)
	})
}
