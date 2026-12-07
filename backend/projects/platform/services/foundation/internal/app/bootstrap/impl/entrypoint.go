package impl

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
	"grovehub/services/foundation/internal/resources/migrations"
)

// NewBootstrap implements the shared typed service construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{
		BuildRuntime: func(_ context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
			return New(input.Logger, input.DB, input.Events, input.Authorization).Build()
		},
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if !helpers.ValidDatabase(db) {
		return constants.ErrMigrationDatabaseRequired
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(constants.MigrationDatabaseAccessErrorFormat, err)
	}

	return migrations.Migrate(ctx, sqlDB)
}
