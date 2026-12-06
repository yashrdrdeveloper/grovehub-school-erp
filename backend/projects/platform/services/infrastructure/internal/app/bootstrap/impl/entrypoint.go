package impl

import (
	"context"
	"errors"
	"fmt"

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
		return errors.New("infrastructure migrations require a database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("access infrastructure migration database: %w", err)
	}
	return migrations.Migrate(ctx, sqlDB)
}
