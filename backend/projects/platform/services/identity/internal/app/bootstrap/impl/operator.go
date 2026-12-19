package impl

import (
	"context"
	"errors"
	"fmt"
	"grovehub/services/identity/internal/resources/migrations"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	foundationperson "grovehub/services/foundation/client/person"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	foundationaccessorimpl "grovehub/services/identity/internal/app/accessor/foundation/impl"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	adminserviceimpl "grovehub/services/identity/internal/app/services/bootstrapadmin/impl"
	provisionimpl "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/impl"
	"grovehub/services/identity/internal/app/strategies/command/bootstrapadmin"
	"grovehub/services/identity/internal/app/strategies/command/mailreconcile"
	"grovehub/services/identity/internal/app/strategies/command/rbacprovision"
)

type PersonClientFactory func(context.Context) (foundationperson.Client, func(), error)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error, personClientFactory ...PersonClientFactory) platformbootstrap.Service[*gorm.DB] {
	var personFactory PersonClientFactory
	if len(personClientFactory) == 1 {
		personFactory = personClientFactory[0]
	}
	return NewOperatorRegistrationWithFactories(migrate, personFactory, nil)
}

func NewOperatorRegistrationWithFactories(
	migrate func(context.Context, *gorm.DB) error,
	personClientFactory PersonClientFactory,
	mailClientFactory func(context.Context) (integrationaccessor.MailClient, func(), error),
) platformbootstrap.Service[*gorm.DB] {
	var accessorFactory func(context.Context) (foundationaccessor.Accessor, func(), error)
	if personClientFactory != nil {
		accessorFactory = func(ctx context.Context) (foundationaccessor.Accessor, func(), error) {
			client, cleanup, err := personClientFactory(ctx)
			if err != nil {
				return nil, cleanup, err
			}
			return foundationaccessorimpl.New(client), cleanup, nil
		}
	}
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
		RegisterCommands: func(db command.Database[*gorm.DB]) map[string]command.Command {
			bootstrapAdmin := bootstrapadmin.New(db, bootstrapadmin.FoundationClientFactory(accessorFactory), adminserviceimpl.New(provisionimpl.New()))
			return map[string]command.Command{
				constants.BootstrapAdminCommand: bootstrapAdmin,
				constants.MailReconcileCommand:  mailreconcile.New(db, mailClientFactory),
				constants.RBACProvisionCommand:  rbacprovision.New(),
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

func NewOperatorBootstrapWithFoundation(factory PersonClientFactory) platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration, factory)
}

func NewOperatorBootstrapWithClients(
	foundationFactory PersonClientFactory,
	mailFactory func(context.Context) (integrationaccessor.MailClient, func(), error),
) platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistrationWithFactories(runMigration, foundationFactory, mailFactory)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if db == nil || db.Config == nil {
		return errors.New(constants.DatabaseRequired)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(constants.MigrationDatabaseError, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}
