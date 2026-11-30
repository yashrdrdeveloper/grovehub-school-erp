package storage

import "context"

// TableStats is a PostgreSQL catalog projection, not a persisted entity.
type TableStats struct {
	Name          string
	TableBytes    int64
	IndexBytes    int64
	TotalBytes    int64
	EstimatedRows int64
	DeadRows      int64
}

type Repository interface {
	Inspect(ctx context.Context, expectedDatabase string) ([]TableStats, error)
}
