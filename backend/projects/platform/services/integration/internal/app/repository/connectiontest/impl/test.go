package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/connectiontest"
	"grovehub/services/integration/internal/app/repository/connectiontest/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ connectiontest.Repository = (*Repository)(nil)

func New(db *gorm.DB) connectiontest.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, test entity.ConnectionTest) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Insert, test.ID, test.ConnectionID, test.Direction, test.Status, test.Detail, test.StartedAt, test.CompletedAt).Error
}
func (repository *Repository) ListByConnection(ctx context.Context, connectionID string, limit int) ([]entity.ConnectionTest, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, database.ErrMissingDatabase
	}
	var values []entity.ConnectionTest
	err := database.TransactionDB(ctx, repository.db).Where(query.List, connectionID).Order(query.Order).Limit(limit).Find(&values).Error
	return values, err
}
