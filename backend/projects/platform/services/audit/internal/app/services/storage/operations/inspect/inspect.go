package inspect

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/storage"
)

type Operation interface {
	Inspect(context.Context, string) ([]dto.StorageTable, error)
}
