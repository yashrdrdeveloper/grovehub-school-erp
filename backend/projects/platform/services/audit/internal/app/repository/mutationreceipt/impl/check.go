package impl

import (
	"context"
	"grovehub/services/audit/internal/app/repository/mutationreceipt/constants/query"
)

func (repository *Repository) Check(ctx context.Context) error {
	return repository.db.WithContext(ctx).Exec(query.CheckStorage).Error
}
