package storage

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/storage"
)

// TableStats is a read-only PostgreSQL catalog projection used only by diagnostics.
type TableStats struct {
	Name          string
	TableBytes    int64
	IndexBytes    int64
	TotalBytes    int64
	EstimatedRows int64
	DeadRows      int64
}

type Inspector interface {
	Inspect(context.Context, string) ([]TableStats, error)
}

type Service interface {
	Inspect(ctx context.Context, expectedDatabase string) ([]dto.StorageTable, error)
}
