package impl

import (
	"context"
	"errors"
	"fmt"
	errorconstants "grovehub/services/integration/internal/app/constants/error"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/integration/internal/app/bootstrap"
	"grovehub/services/integration/internal/resources/migrations"
)

// NewBootstrap implements the shared typed service construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{
		BuildRuntime: func(_ context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
			return New(input).Build()
		},
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New(errorconstants.IntegrationMigrationsRequireADatabaseMessage)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessIntegrationMigrationDatabaseFormat, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}
