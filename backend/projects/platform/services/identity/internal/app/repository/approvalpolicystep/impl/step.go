package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalpolicystep"
	"grovehub/services/identity/internal/app/repository/approvalpolicystep/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ approvalpolicystep.Repository = (*Repository)(nil)

func New(db *gorm.DB) approvalpolicystep.Repository { return &Repository{db: db} }
func (repository *Repository) Create(ctx context.Context, step entity.ApprovalPolicyStep) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Create, step.TenantID, step.PolicyID, step.StepNumber, step.RequiredPermissionCode, step.RequiredRoleID).Error
}

func (repository *Repository) ListByPolicy(ctx context.Context, tenantID, policyID string) ([]entity.ApprovalPolicyStep, error) {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, database.ErrMissingDatabase
	}
	steps := make([]entity.ApprovalPolicyStep, 0)
	err := database.TransactionDB(ctx, repository.db).Raw(query.ListByPolicy, tenantID, policyID).Scan(&steps).Error
	return steps, err
}
