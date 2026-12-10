package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/tenantfeature"
	"grovehub/services/identity/internal/app/repository/tenantfeature/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ tenantfeature.Repository = (*Repository)(nil)

func New(db *gorm.DB) tenantfeature.Repository { return &Repository{db: db} }

func NewChangeRepository(db *gorm.DB) tenantfeature.ChangeRepository { return &Repository{db: db} }

func NewReader(db *gorm.DB) tenantfeature.Reader { return &Repository{db: db} }

func (repository *Repository) Set(ctx context.Context, value entity.TenantFeature) error {
	_, err := repository.SetIfChanged(ctx, value)
	return err
}

func (repository *Repository) SetIfChanged(ctx context.Context, value entity.TenantFeature) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.Set, value.TenantID, value.FeatureID, value.Enabled)
	return result.RowsAffected == 1, result.Error
}

func (repository *Repository) IsEnabled(ctx context.Context, tenantID string, featureCode string) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	var count int64
	if err := database.TransactionDB(ctx, repository.db).Raw(query.IsEnabled, tenantID, featureCode).Scan(&count).Error; err != nil {
		return false, err
	}
	return count == 1, nil
}
