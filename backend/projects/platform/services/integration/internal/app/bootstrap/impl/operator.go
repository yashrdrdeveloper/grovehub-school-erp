package impl

import (
	"context"
	"errors"
	"fmt"
	mailclient "grovehub/services/integration/client/mail"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	configconstants "grovehub/services/integration/internal/app/config/constants"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/resources/migrations"
	"os"
	"strings"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: "integration",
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
		return errors.New(errorconstants.IntegrationMigrationsRequireADatabaseMessage)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf(errorconstants.AccessIntegrationMigrationDatabaseFormat, err)
	}
	return migrations.Migrate(ctx, sqlDB)
}

// NewOperatorMailClient opens Integration's own runtime role for the trusted
// Identity operator. It never reuses Identity's database handle.
func NewOperatorMailClient(ctx context.Context) (mailclient.Client, func(), error) {
	if ctx == nil {
		return nil, nil, errors.New(errorconstants.CouldNotConnectToIntegrationRuntimeDatabaseMessage)
	}
	dsn := strings.TrimSpace(os.Getenv(configconstants.IntegrationDatabaseURL))
	if dsn == "" {
		return nil, nil, errors.New(errorconstants.INTEGRATIONDATABASEURLIsRequiredMessage)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return nil, nil, errors.New(errorconstants.CouldNotOpenIntegrationRuntimeDatabaseMessage)
	}
	// The PostgreSQL dialector initializes a database/sql pool on successful Open.
	raw, _ := db.DB()
	if err := raw.PingContext(ctx); err != nil {
		_ = raw.Close()
		return nil, nil, errors.New(errorconstants.CouldNotConnectToIntegrationRuntimeDatabaseMessage)
	}
	var role string
	if err := db.WithContext(ctx).Raw(bootstrapconstants.DatabaseOwnerQuery).Scan(&role).Error; err != nil || role != bootstrapconstants.RuntimeDatabaseRole {
		_ = raw.Close()
		return nil, nil, errors.New(errorconstants.IntegrationDatabaseMustUseGrovehubIntegrationRuntimeMessage)
	}
	return NewMailClient(db), func() { _ = raw.Close() }, nil
}
