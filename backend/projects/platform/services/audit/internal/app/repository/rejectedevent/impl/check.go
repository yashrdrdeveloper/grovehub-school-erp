package impl

import (
	"context"
	"grovehub/services/audit/internal/app/repository/rejectedevent/constants/query"
)

func (r *Repository) Check(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec(query.CheckStorage).Error
}
