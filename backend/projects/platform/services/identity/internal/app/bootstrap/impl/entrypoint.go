package impl

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	foundationperson "grovehub/services/foundation/client/person"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/resources/migrations"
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

func NewOperatorBootstrapWithFoundation(factory func(*gorm.DB) (foundationperson.Client, error)) platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration, factory)
}

func NewOperatorBootstrapWithClients(
	foundationFactory func(*gorm.DB) (foundationperson.Client, error),
	mailFactory func(context.Context) (integrationaccessor.MailClient, func(), error),
) platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistrationWithFactories(runMigration, foundationFactory, mailFactory)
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
