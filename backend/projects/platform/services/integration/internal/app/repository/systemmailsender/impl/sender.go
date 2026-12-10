package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/systemmailsender"
	"grovehub/services/integration/internal/app/repository/systemmailsender/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ systemmailsender.Repository = (*Repository)(nil)

func New(db *gorm.DB) systemmailsender.Repository { return &Repository{db: db} }
func (repository *Repository) Get(ctx context.Context, tenantID string) (entity.SystemMailSender, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.SystemMailSender{}, database.ErrMissingDatabase
	}
	var sender entity.SystemMailSender
	err := database.TransactionDB(ctx, repository.db).Where(query.Tenant, tenantID).Take(&sender).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.SystemMailSender{}, systemmailsender.ErrNotFound
	}
	return sender, err
}
func (repository *Repository) Set(ctx context.Context, sender entity.SystemMailSender) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Set, sender.TenantID, sender.ConnectionID, sender.UpdatedAt).Error
}
