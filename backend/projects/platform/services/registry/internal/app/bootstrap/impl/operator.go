package impl

import (
	"context"
	"errors"
	"fmt"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	"grovehub/services/registry/internal/resources/migrations"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	"grovehub/services/registry/internal/app/bootstrap/constants"
	"grovehub/services/registry/internal/app/strategies/command/bootstrapadmin"
	bootstrapadminconstants "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/constants"
	listtenants "grovehub/services/registry/internal/app/strategies/command/listtenants"
	listtenantsconstants "grovehub/services/registry/internal/app/strategies/command/listtenants/constants"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
		RegisterCommands: func(db command.Database[*gorm.DB]) map[string]command.Command {
			return map[string]command.Command{
				bootstrapadminconstants.Name: bootstrapadmin.New(db),
				listtenantsconstants.Name:    listtenants.New(db),
			}
		},
		MigrationPlan: platformbootstrap.Migration[*gorm.DB]{
			Target: platformbootstrap.BusinessDatabase,
			Run:    migrate,
		},
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil || db.Config == nil {
		return errors.New(errorconstants.RegistryMigrationsRequireADatabaseMessage)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessRegistryMigrationDatabaseFormat, err)
	}

	return migrations.Migrate(ctx, sqlDB)
}
