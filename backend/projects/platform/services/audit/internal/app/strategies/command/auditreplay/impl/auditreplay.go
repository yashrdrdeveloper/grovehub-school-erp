package impl

import (
	"context"
	"io"

	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay"
	constants "grovehub/services/audit/internal/app/strategies/command/auditreplay/constants"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay/helpers"
	shared "grovehub/services/audit/internal/app/strategies/command/helpers"
)

// @Strategy
type strategy struct {
	database command.Database[*gorm.DB]
	replay   auditreplay.ReplayOperation
}

func New(db command.Database[*gorm.DB]) command.Command {
	return NewWithReplaySource(db, nil)
}

func NewWithReplaySource(db command.Database[*gorm.DB], factory auditreplay.ReplaySourceFactory) command.Command {
	return NewWithReplay(db, func(ctx context.Context, auditDB, businessDB *gorm.DB, request dto.Request) (dto.Result, error) {
		if factory == nil {
			return dto.Result{}, auditreplay.ErrInfrastructureReplaySourceRequired
		}
		return helpers.Replay(ctx, auditDB, factory(businessDB), request)
	})
}

func NewWithReplay(db command.Database[*gorm.DB], operation auditreplay.ReplayOperation) command.Command {
	return &strategy{database: db, replay: operation}
}

func (s *strategy) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	return shared.RunJSON(ctx, args, output, diagnostics, constants.Name+":", helpers.Parse,
		func(ctx context.Context, options auditreplay.Options) (dto.Result, error) {
			return helpers.Execute(ctx, s.database, s.replay, options)
		},
	)
}
