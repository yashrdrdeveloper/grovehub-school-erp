package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvalrequeststep"
	"grovehub/services/identity/internal/app/repository/approvalrequeststep/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ approvalrequeststep.Repository = (*Repository)(nil)

func New(db *gorm.DB) approvalrequeststep.Repository { return &Repository{db: db} }
func (repository *Repository) Insert(ctx context.Context, step entity.ApprovalRequestStep) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Insert, step.TenantID, step.RequestID, step.StepNumber, step.RequiredPermissionCode, step.RequiredRoleID).Error
}
