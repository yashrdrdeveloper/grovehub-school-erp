package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/repository/feature/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ feature.Repository = (*Repository)(nil)

func New(db *gorm.DB) feature.Repository { return &Repository{db: db} }

func NewProjectRepository(db *gorm.DB) feature.ProjectRepository { return &Repository{db: db} }

func NewProjectLifecycleRepository(db *gorm.DB) feature.ProjectLifecycleRepository {
	return &Repository{db: db}
}

func (repository *Repository) Create(ctx context.Context, value entity.Feature) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.Insert, value.FeatureID, value.Code, value.Module, value.Name)
	return result.RowsAffected > 0, result.Error
}

func (repository *Repository) CreateForProject(ctx context.Context, value entity.Feature) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.InsertForProject, value.FeatureID, value.Code, value.Module, value.Name, value.ProjectID)
	return result.RowsAffected > 0, result.Error
}

func (repository *Repository) GetByCode(ctx context.Context, code string) (entity.Feature, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.Feature{}, database.ErrMissingDatabase
	}
	var value entity.Feature
	result := database.TransactionDB(ctx, repository.db).Raw(query.GetByCode, code).Scan(&value)
	if result.Error != nil {
		return entity.Feature{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.Feature{}, feature.ErrNotFound
	}
	return value, nil
}

func (repository *Repository) GetByCodeForProject(ctx context.Context, code, projectID string) (entity.Feature, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.Feature{}, database.ErrMissingDatabase
	}
	var value entity.Feature
	result := database.TransactionDB(ctx, repository.db).Raw(query.GetByCodeForProject, code, projectID).Scan(&value)
	if result.Error != nil {
		return entity.Feature{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.Feature{}, feature.ErrNotFound
	}
	return value, nil
}

func (repository *Repository) ActiveForProject(ctx context.Context, projectID, code string) (string, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return "", database.ErrMissingDatabase
	}
	var id string
	result := database.TransactionDB(ctx, repository.db).Raw(query.ActiveForProject, projectID, code).Scan(&id)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected != 1 || utils.IsEmpty(id) {
		return "", feature.ErrNotFound
	}
	return id, nil
}

func (repository *Repository) ActivateForProject(ctx context.Context, projectID, code string) (int, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.ActivateForProject, projectID, code)
	if result.Error != nil {
		return 0, result.Error
	}
	if _, err := repository.ActiveForProject(ctx, projectID, code); err != nil {
		return 0, err
	}
	return int(result.RowsAffected), nil
}

func (repository *Repository) ActivateByCode(ctx context.Context, code string) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.ActivateByCode, code).Error
}
