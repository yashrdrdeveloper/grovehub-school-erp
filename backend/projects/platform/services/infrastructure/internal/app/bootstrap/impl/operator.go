package impl

import (
	"context"
	"errors"
	"fmt"
	errorconstants "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/resources/migrations"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
	mapperimpl "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
	repositoryimpl "grovehub/services/infrastructure/internal/app/repository/messaging/impl"
	eventstoreimpl "grovehub/services/infrastructure/internal/app/services/eventstore/impl"
	publishedimpl "grovehub/services/infrastructure/internal/app/services/replaysource/operations/published/impl"
	validatorimpl "grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: "infrastructure",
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
		return errors.New(errorconstants.InfrastructureMigrationsRequireADatabaseMessage)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessInfrastructureMigrationDatabaseFormat, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}

// NewEventStore composes Infrastructure's trusted operator event-store boundary.
func NewEventStore(db *gorm.DB) messaging.EventStore {
	return eventstoreimpl.New(repositoryimpl.New(db), validatorimpl.New(), mapperimpl.New())
}

// NewReplaySource composes Infrastructure's read-only operator replay boundary.
func NewReplaySource(db *gorm.DB) messaging.ReplaySource {
	return publishedimpl.New(repositoryimpl.New(db))
}
