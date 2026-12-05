package impl

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/core/database"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/capability"
	repositoryconstants "grovehub/services/registry/internal/app/repository/constants"
)

type Repository struct{ db *gorm.DB }

var _ capability.Repository = (*Repository)(nil)

func New(db *gorm.DB) capability.Repository { return &Repository{db: db} }

func (r *Repository) Register(ctx context.Context, values []entity.Capability) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("registry capability repository unavailable")
	}
	registered := 0
	db := database.TransactionDB(ctx, r.db)
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, value := range values {
			result := tx.Exec(`INSERT INTO registry.capabilities(code, scope, registered_by_workload_id)
VALUES (?, ?, ?) ON CONFLICT (code, scope) DO NOTHING`, value.Code, value.Scope, value.RegisteredByWorkload)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 1 {
				registered++
				continue
			}
			var existing sql.NullString
			if err := tx.Raw(`SELECT registered_by_workload_id::text FROM registry.capabilities WHERE code = ? AND scope = ?`, value.Code, value.Scope).Scan(&existing).Error; err != nil {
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
