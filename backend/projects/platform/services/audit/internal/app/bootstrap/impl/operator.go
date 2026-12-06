package impl

import (
	"context"

	"gorm.io/gorm"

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
