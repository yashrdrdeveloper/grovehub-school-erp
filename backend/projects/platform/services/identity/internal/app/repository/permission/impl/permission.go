package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/repository/permission/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ permission.Repository = (*Repository)(nil)

func New(db *gorm.DB) permission.Repository { return &Repository{db: db} }

func NewProjectRepository(db *gorm.DB) permission.ProjectRepository { return &Repository{db: db} }

func NewProjectLifecycleRepository(db *gorm.DB) permission.ProjectLifecycleRepository {
	return &Repository{db: db}
}

func NewTenantCatalogReader(db *gorm.DB) permission.TenantCatalogReader { return &Repository{db: db} }

func NewTenantCatalogLister(db *gorm.DB) permission.TenantCatalogLister { return &Repository{db: db} }

func (repository *Repository) Create(ctx context.Context, value entity.Permission) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.Insert, value.PermissionID, value.Code, value.Module, value.Name, value.FeatureID)
	return result.RowsAffected > 0, result.Error
}

func (repository *Repository) CreateForProject(ctx context.Context, value entity.Permission) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	result := database.TransactionDB(ctx, repository.db).Exec(query.InsertForProject, value.PermissionID, value.Code, value.Module, value.Name, value.FeatureID, value.ProjectID)
	return result.RowsAffected > 0, result.Error
}

func (repository *Repository) GetByCode(ctx context.Context, code string) (entity.Permission, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.Permission{}, database.ErrMissingDatabase
	}
	var value entity.Permission
	result := database.TransactionDB(ctx, repository.db).Raw(query.GetByCode, code).Scan(&value)
	if result.Error != nil {
		return entity.Permission{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.Permission{}, permission.ErrNotFound
	}
	return value, nil
}

func (repository *Repository) GetByCodeForProject(ctx context.Context, code, projectID string) (entity.Permission, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return entity.Permission{}, database.ErrMissingDatabase
	}
	var value entity.Permission
	result := database.TransactionDB(ctx, repository.db).Raw(query.GetByCodeForProject, code, projectID).Scan(&value)
	if result.Error != nil {
		return entity.Permission{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.Permission{}, permission.ErrNotFound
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
		return "", permission.ErrNotFound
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

func (repository *Repository) FindActiveForTenant(ctx context.Context, code, tenantID, projectID string) (permission.TenantPermission, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return permission.TenantPermission{}, database.ErrMissingDatabase
	}
	var value permission.TenantPermission
	result := database.TransactionDB(ctx, repository.db).Raw(query.FindActiveForTenant, code, projectID, tenantID).Scan(&value)
	if result.Error != nil {
		return permission.TenantPermission{}, result.Error
	}
	if result.RowsAffected != 1 || utils.IsEmpty(value.ID) {
		return permission.TenantPermission{}, permission.ErrNotFound
	}
	return value, nil
}

func (repository *Repository) AvailableForTenant(ctx context.Context, tenantID, projectID string) ([]permission.CatalogEntry, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, database.ErrMissingDatabase
	}
	rows := make([]permission.CatalogEntry, 0)
	err := database.TransactionDB(ctx, repository.db).Raw(query.AvailableForTenant, tenantID, projectID).Scan(&rows).Error
	return rows, err
}
