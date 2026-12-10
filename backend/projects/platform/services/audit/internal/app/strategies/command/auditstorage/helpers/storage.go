package helpers

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	storage "grovehub/services/audit/internal/app/dto/storage"
	storagemapper "grovehub/services/audit/internal/app/mappers/storage/impl"
	diagnosticsimpl "grovehub/services/audit/internal/app/services/storage/diagnostics/impl"
	storageimpl "grovehub/services/audit/internal/app/services/storage/impl"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage/constants"
)

func Inspect(ctx context.Context, db *gorm.DB, expected string) ([]storage.StorageTable, error) {
	return storageimpl.New(diagnosticsimpl.New(db), storagemapper.NewStorageMapper()).Inspect(ctx, expected)
}

func Execute(ctx context.Context, database command.Database[*gorm.DB], inspect auditstorage.Inspector, expected string) ([]storage.StorageTable, error) {
	db, closeDB, err := database.Audit(ctx, nil)
	if err != nil {
		return nil, constants.ErrConnection
	}
	defer closeDB()

	tables, err := inspect(ctx, db, expected)
	if err != nil {
		return nil, constants.ErrInspection
	}

	return tables, nil
}
