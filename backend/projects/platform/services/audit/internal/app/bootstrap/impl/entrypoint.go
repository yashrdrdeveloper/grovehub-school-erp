package impl

import (
	"context"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	identityimpl "grovehub/services/audit/internal/app/accessor/identity/impl"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
	replay "grovehub/services/audit/internal/app/dto/replay"
	replaycontract "grovehub/services/audit/internal/app/strategies/command/auditreplay"
	"grovehub/services/audit/internal/resources/migrations"
)

// NewBootstrap implements the shared typed service construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{
		BuildRuntime: func(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
			return New(input.Logger, input.DB, input.Events, identityimpl.New(input.Identity, input.PermissionRegistrar, input.IdentityVerifier), input.Authorization).Build(ctx)
		},
	}
}

func NewOperatorBootstrap() platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration)
}

func NewOperatorBootstrapWithReplaySourceFactory(factory replaycontract.ReplaySourceFactory) platformbootstrap.Service[*gorm.DB] {
	return NewOperatorRegistration(runMigration, factory)
}

func runMigration(ctx context.Context, db *gorm.DB) error {
	if utils.IsNull(db) {
		return coreerrors.NewError(constants.DatabaseRequired)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return migrations.Migrate(ctx, sqlDB)
}

// Replay executes the operator-only replay operation.
func Replay(ctx context.Context, db *gorm.DB, source messaging.ReplaySource, input replay.Request) (replay.Result, error) {
	return helpers.NewReplayService(db, source).Replay(ctx, input)
}
