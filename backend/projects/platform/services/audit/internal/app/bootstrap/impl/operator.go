package impl

import (
	"context"
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	replay "grovehub/services/audit/internal/app/dto/replay"
	replayhelpers "grovehub/services/audit/internal/app/strategies/command/auditreplay/helpers"
	"grovehub/services/audit/internal/resources/migrations"

	"gorm.io/gorm"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	replaycontract "grovehub/services/audit/internal/app/strategies/command/auditreplay"
	auditreplay "grovehub/services/audit/internal/app/strategies/command/auditreplay/impl"
	auditstorage "grovehub/services/audit/internal/app/strategies/command/auditstorage/impl"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error, replayFactories ...replaycontract.ReplaySourceFactory) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
		RegisterCommands: func(db command.Database[*gorm.DB]) map[string]command.Command {
			replayCommand := auditreplay.New(db)
			if len(replayFactories) == 1 && replayFactories[0] != nil {
				replayCommand = auditreplay.NewWithReplaySource(db, replayFactories[0])
			}
			return map[string]command.Command{
				constants.AuditReplay:  replayCommand,
				constants.AuditStorage: auditstorage.New(db),
			}
		},
		MigrationPlan: platformbootstrap.Migration[*gorm.DB]{
			Target: platformbootstrap.AuditDatabase,
			Run:    migrate,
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
	if utils.IsNull(db) || db.Config == nil {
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
	return replayhelpers.NewReplayService(db, source).Replay(ctx, input)
}
