package auditstorage

import (
	"context"

	"gorm.io/gorm"

	dto "grovehub/services/audit/internal/app/dto/storage"
)

// Inspector is the injected execution boundary for the storage command.
type Inspector func(context.Context, *gorm.DB, string) ([]dto.StorageTable, error)
