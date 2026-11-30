package storage

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/storage"
)

type StorageTable = dto.StorageTable

type Service interface {
	Inspect(ctx context.Context, expectedDatabase string) ([]dto.StorageTable, error)
}
