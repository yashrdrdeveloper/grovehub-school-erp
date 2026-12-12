package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/rolepermission"
	"grovehub/services/identity/internal/app/repository/rolepermission/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ rolepermission.Repository = (*Repository)(nil)
var _ rolepermission.ProvisioningRepository = (*Repository)(nil)
var _ rolepermission.ReviewerEligibilityReader = (*Repository)(nil)

func New(db *gorm.DB) rolepermission.Repository { return &Repository{db: db} }

func NewProvisioningRepository(db *gorm.DB) rolepermission.ProvisioningRepository {
	return &Repository{db: db}
}

func NewReviewerEligibilityReader(db *gorm.DB) rolepermission.ReviewerEligibilityReader {
	return &Repository{db: db}
}

func (repository *Repository) Create(ctx context.Context, grant entity.RolePermission) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Insert, grant.TenantID, grant.RoleID, grant.PermissionID, grant.GrantedBy).Error
}

func (repository *Repository) Exists(ctx context.Context, tenantID, permissionID string) (bool, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return false, database.ErrMissingDatabase
	}
	var exists bool
	err := database.TransactionDB(ctx, repository.db).Raw(query.Exists, tenantID, permissionID).Scan(&exists).Error
	return exists, err
}

func (repository *Repository) CountEligibleReviewers(ctx context.Context, tenantID, permissionCode, featureCode string, roleID *string) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, database.ErrMissingDatabase
	}
	var count int64
	err := database.TransactionDB(ctx, repository.db).Raw(query.CountEligibleReviewers, tenantID, permissionCode, featureCode, featureCode, roleID, roleID).Scan(&count).Error
	return count, err
}
func (repository *Repository) Replace(ctx context.Context, tenantID, roleID string, grants []entity.RolePermission) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	db := database.TransactionDB(ctx, repository.db)
	if err := db.Exec(query.Delete, tenantID, roleID).Error; err != nil {
		return err
	}
	for _, grant := range grants {
		if err := db.Exec(query.Insert, grant.TenantID, grant.RoleID, grant.PermissionID, grant.GrantedBy).Error; err != nil {
			return err
		}
	}
	return nil
}
