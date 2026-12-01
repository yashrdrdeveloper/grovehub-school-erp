package impl

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/resources/migrations"
)

// NewServiceBootstrap joins runtime, command and migration registration.
func NewServiceBootstrap() bootstrap.Service {
	return platformbootstrap.RuntimeRegistration[*gorm.DB, bootstrap.Dependencies, bootstrap.Runtime]{
		Service: NewOperatorBootstrap(runMigration),
		BuildRuntime: func(input bootstrap.Dependencies) (bootstrap.Runtime, error) {
			return New(input.Logger, input.DB, input.Foundation, input.Integration, input.Events, input.TenantState...).Build()
		},
	}
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New(constants.DatabaseRequired)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(constants.MigrationDatabaseError, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}
