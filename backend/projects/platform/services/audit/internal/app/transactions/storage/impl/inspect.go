package impl

import (
	"context"
	"database/sql"
	"strings"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/services/storage"
	"grovehub/services/audit/internal/app/services/storage/diagnostics/constants"
	"grovehub/services/audit/internal/app/transactions/storage/constants/query"
)

type diagnostics struct{ db *gorm.DB }

var _ storage.Inspector = (*diagnostics)(nil)

func New(db *gorm.DB) storage.Inspector { return &diagnostics{db: db} }

func (d *diagnostics) Inspect(ctx context.Context, expectedDatabase string) ([]storage.TableStats, error) {
	if utils.IsNull(d) || utils.IsNull(d.db) || utils.IsEmpty(expectedDatabase) || strings.TrimSpace(expectedDatabase) != expectedDatabase {
		return nil, constants.ErrDatabaseRequired
	}
	pool, err := d.db.DB()
	if err != nil {
		return nil, err
	}
	tx, err := pool.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var database string
	if err := tx.QueryRowContext(ctx, query.CurrentDatabase).Scan(&database); err != nil {
		return nil, err
	}
	if database != expectedDatabase {
		return nil, constants.ErrDatabaseMismatch
	}
	rows, err := tx.QueryContext(ctx, query.TableStats)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]storage.TableStats, 0, constants.ExpectedTableCount)
	for rows.Next() {
		var table storage.TableStats
		if err := rows.Scan(&table.Name, &table.TableBytes, &table.IndexBytes, &table.TotalBytes, &table.EstimatedRows, &table.DeadRows); err != nil {
			return nil, err
		}
		result = append(result, table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) != constants.ExpectedTableCount {
		return nil, constants.ErrIncompleteSchema
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}
