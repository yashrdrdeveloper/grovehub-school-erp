package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/approvalpolicy/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ approvalpolicy.Repository = (*Repository)(nil)

func New(db *gorm.DB) approvalpolicy.Repository { return &Repository{db: db} }
func (repository *Repository) CurrentVersion(ctx context.Context, tenantID string, requestType kind.RequestType) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return 0, database.ErrMissingDatabase
	}
	var version int64
	err := database.TransactionDB(ctx, repository.db).Raw(query.CurrentVersion, tenantID, requestType).Scan(&version).Error
	return version, err
}
func (repository *Repository) Deactivate(ctx context.Context, tenantID string, requestType kind.RequestType) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Deactivate, tenantID, requestType).Error
}
func (repository *Repository) Create(ctx context.Context, policy entity.ApprovalPolicy) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Create, policy.PolicyID, policy.TenantID, policy.RequestType, policy.Version, policy.CreatedBy).Error
}
