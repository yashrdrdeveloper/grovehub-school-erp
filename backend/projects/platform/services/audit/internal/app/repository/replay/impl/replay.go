package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/replay"
	"grovehub/services/audit/internal/app/repository/replay/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ replay.Repository = (*Repository)(nil)

func New(db *gorm.DB) replay.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Insert(ctx context.Context, run entity.ReplayRun) error {
	return coredatabase.TransactionDB(ctx, repository.db).Exec(
		query.Insert, run.ReplayID, run.ProjectID, run.TenantID,
		run.SourceEventID, run.AuditID, run.OperatorLabel,
	).Error
}
