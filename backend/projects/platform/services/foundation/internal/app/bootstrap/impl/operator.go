package impl

import (
	"context"
	"errors"
	"fmt"
	"grovehub/libs/core/utils"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/foundation/internal/app/accessor/infrastructure/impl"
	"grovehub/services/foundation/internal/resources/migrations"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/helpers"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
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
	if !helpers.ValidDatabase(db) {
		return constants.ErrMigrationDatabaseRequired
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(constants.MigrationDatabaseAccessErrorFormat, err)
	}

	return migrations.Migrate(ctx, sqlDB)
}

func NewOperatorPersonClient(db *gorm.DB, events infrastructure.EventStore) (foundationclient.Client, error) {
	if utils.IsNull(db) || utils.IsNull(events) {
		return nil, errors.New(constants.OperatorPersonClientDependenciesMessage)
	}
	// The operator supplies its command context on the database session.
	if db.Statement == nil {
		return nil, errors.New(constants.OperatorPersonClientDependenciesMessage)
	}
	parent := db.Statement.Context
	if parent == nil {
		return nil, errors.New(constants.OperatorPersonClientDependenciesMessage)
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	schemaCtx, cancel := context.WithTimeout(parent, constants.SchemaCheckTimeout)
	defer cancel()
	repositories := newRepositories(db)
	if err := repositories.checkSchema(schemaCtx); err != nil {
		return nil, err
	}
	b := &composition{db: db, events: infrastructureimpl.NewEventStore(events)}
	services := newServices(repositories, b.newEvents())
	return newClient(newController(services)), nil
}
