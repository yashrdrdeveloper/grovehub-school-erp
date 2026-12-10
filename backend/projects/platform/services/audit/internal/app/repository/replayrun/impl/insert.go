package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/replayrun/constants/query"
)

func (repository *Repository) Insert(ctx context.Context, run entity.ReplayRun) error {
	return coredatabase.TransactionDB(ctx, repository.db).Exec(
		query.Insert, run.ReplayID, run.ProjectID, run.TenantID,
		run.SourceEventID, run.AuditID, run.OperatorLabel,
	).Error
}
