package impl

import (
	"context"
	"errors"
	"fmt"
	errorconstants "grovehub/services/registry/internal/app/constants/error"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"

	"grovehub/services/registry/internal/app/bootstrap"
	"grovehub/services/registry/internal/resources/migrations"
)

func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{
		BuildRuntime: func(_ context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) { return Build(input) },
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New(errorconstants.RegistryMigrationsRequireADatabaseMessage)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessRegistryMigrationDatabaseFormat, err)
	}

	return migrations.Migrate(ctx, sqlDB)
}
