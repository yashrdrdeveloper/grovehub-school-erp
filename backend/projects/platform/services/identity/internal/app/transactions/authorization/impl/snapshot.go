package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/transactions/authorization"
	queries "grovehub/services/identity/internal/app/transactions/authorization/constants/query"
)

type SnapshotReader struct{ db *gorm.DB }

var _ authorization.SnapshotReader = (*SnapshotReader)(nil)

func NewSnapshotReader(db *gorm.DB) authorization.SnapshotReader { return &SnapshotReader{db: db} }

func (reader *SnapshotReader) LoadSnapshotRows(ctx context.Context, projectID, tenantID, accountID string) ([]authorization.SnapshotRow, error) {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.db) {
		return nil, coredatabase.ErrMissingDatabase
	}
	rows := make([]authorization.SnapshotRow, 0)
	if err := coredatabase.TransactionDB(ctx, reader.db).Raw(queries.SnapshotQuery, projectID, tenantID, accountID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
