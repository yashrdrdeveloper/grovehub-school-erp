package impl

import (
	"context"
	"database/sql"
	"strings"

	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/storage"
	"grovehub/services/audit/internal/app/repository/storage/constants"
	"grovehub/services/audit/internal/app/repository/storage/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ storage.Repository = (*Repository)(nil)

func New(db *gorm.DB) storage.Repository {
	return &Repository{db: db}
}

func (repository *Repository) Inspect(ctx context.Context, expectedDatabase string) ([]storage.TableStats, error) {
	if repository.db == nil || expectedDatabase == "" || strings.TrimSpace(expectedDatabase) != expectedDatabase {
		return nil, constants.ErrDatabaseRequired
	}
	pool, err := repository.db.DB()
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
