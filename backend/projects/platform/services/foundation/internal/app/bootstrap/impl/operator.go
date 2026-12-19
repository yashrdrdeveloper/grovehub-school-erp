package impl

import (
	"context"
	"fmt"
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
