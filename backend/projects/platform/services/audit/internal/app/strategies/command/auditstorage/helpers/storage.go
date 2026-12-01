package helpers

import (
	"context"

	"gorm.io/gorm"

	storage "grovehub/services/audit/internal/app/dto/storage"
	repositoryimpl "grovehub/services/audit/internal/app/repository/storage/impl"
	storageimpl "grovehub/services/audit/internal/app/services/storage/impl"
	"grovehub/services/audit/internal/app/strategies/command"
	"grovehub/services/audit/internal/app/strategies/command/auditstorage/constants"
)

type Inspector func(context.Context, *gorm.DB, string) ([]storage.StorageTable, error)

func Inspect(ctx context.Context, db *gorm.DB, expected string) ([]storage.StorageTable, error) {
	return storageimpl.New(repositoryimpl.New(db)).Inspect(ctx, expected)
}

func Execute(ctx context.Context, database command.Database[*gorm.DB], inspect Inspector, expected string) ([]storage.StorageTable, error) {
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
