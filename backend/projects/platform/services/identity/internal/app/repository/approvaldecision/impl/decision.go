package impl

import (
	"context"
	"gorm.io/gorm"
	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/approvaldecision"
	"grovehub/services/identity/internal/app/repository/approvaldecision/constants/query"
)

type Repository struct{ db *gorm.DB }

var _ approvaldecision.Repository = (*Repository)(nil)

func New(db *gorm.DB) approvaldecision.Repository { return &Repository{db: db} }
func (repository *Repository) Insert(ctx context.Context, decision entity.ApprovalDecision) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return database.ErrMissingDatabase
	}
	return database.TransactionDB(ctx, repository.db).Exec(query.Insert, decision.TenantID, decision.RequestID, decision.RequesterID, decision.StepNumber, decision.ReviewerID, decision.Decision, decision.Comment, decision.CreatedAt).Error
}
