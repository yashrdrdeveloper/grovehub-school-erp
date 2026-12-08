package impl

import (
	"context"
	"errors"
	"fmt"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/infrastructure/internal/app/bootstrap"
	"grovehub/services/infrastructure/internal/resources/migrations"
)

// NewBootstrap implements the shared typed service construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{
		BuildRuntime: func(_ context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
			return New(input.Config, input.DB, input.Logger).Build()
		},
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New(errorconstants.InfrastructureMigrationsRequireADatabaseMessage)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessInfrastructureMigrationDatabaseFormat, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}
