package impl

import (
	"context"
	"database/sql"
	"errors"
	errorconstants "grovehub/services/registry/internal/app/constants/error"

	"gorm.io/gorm"

	"grovehub/libs/core/database"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/capability"
	queryconstants "grovehub/services/registry/internal/app/repository/capability/constants"
	repositoryconstants "grovehub/services/registry/internal/app/repository/constants"
)

type Repository struct{ db *gorm.DB }

var _ capability.Repository = (*Repository)(nil)

func New(db *gorm.DB) capability.Repository { return &Repository{db: db} }

func (r *Repository) Register(ctx context.Context, values []entity.Capability) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New(errorconstants.RegistryCapabilityRepositoryUnavailableMessage)
	}
	registered := 0
	db := database.TransactionDB(ctx, r.db)
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, value := range values {
			result := tx.Exec(queryconstants.RegisterCapabilities, value.Code, value.Scope, value.RegisteredByWorkload)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 1 {
				registered++
				continue
			}
			var existing sql.NullString
			if err := tx.Raw(queryconstants.RegisteredByCapability, value.Code, value.Scope).Scan(&existing).Error; err != nil {
				return err
			}
			if !existing.Valid || existing.String != value.RegisteredByWorkload {
				return repositoryconstants.ErrConflict
			}
		}
		return nil
	})
	return registered, err
}

// RegisterBootstrap provisions the source-owned capability catalog from the
// trusted service composition. It inserts no workload grants and does not
// overwrite an existing workload-owned registration.
func (r *Repository) RegisterBootstrap(ctx context.Context, values []entity.Capability) (int, error) {
	if r == nil || r.db == nil || ctx == nil || ctx.Err() != nil {
		return 0, errors.New(errorconstants.RegistryCapabilityRepositoryUnavailableMessage)
	}
	registered := 0
	db := database.TransactionDB(ctx, r.db)
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, value := range values {
			var conflictingScope bool
			if err := tx.Raw(queryconstants.CapabilityScopeConflict, value.Code, value.Scope).Scan(&conflictingScope).Error; err != nil {
				return err
			}
			if conflictingScope {
				return repositoryconstants.ErrConflict
			}
			result := tx.Exec(queryconstants.RegisterUnownedCapabilities, value.Code, value.Scope)
			if result.Error != nil {
				return result.Error
			}
			registered += int(result.RowsAffected)
		}
		return nil
	})
	return registered, err
}
