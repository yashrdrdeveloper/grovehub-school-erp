package helpers

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	bootstraphelpers "grovehub/services/audit/internal/app/bootstrap/helpers"
	replay "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay"
	"grovehub/services/audit/internal/app/strategies/command/auditreplay/constants"
	"grovehub/services/infrastructure"
)

func Replay(ctx context.Context, auditDB, businessDB *gorm.DB, request replay.Request) (replay.Result, error) {
	// This operator command composes the Infrastructure-owned replay source; it does not interpret foreign event schemas.
	return bootstraphelpers.NewReplayService(auditDB, infrastructure.NewReplaySource(businessDB)).Replay(ctx, request)
}

func Execute(ctx context.Context, database command.Database[*gorm.DB], operation auditreplay.ReplayOperation, options auditreplay.Options) (replay.Result, error) {
	db, closeDB, err := database.Business(ctx)
	if err != nil {
		return replay.Result{}, constants.ErrBusinessConnection
	}
	defer closeDB()

	current, err := database.CurrentName(ctx, db)
	if err != nil || current != options.Database {
		return replay.Result{}, constants.ErrBusinessDatabaseMismatch
	}

	auditDB, closeAudit, err := database.Audit(ctx, db)
	if err != nil {
		return replay.Result{}, err
	}
	defer closeAudit()

	current, err = database.CurrentName(ctx, auditDB)
	if err != nil || current != options.AuditDatabase {
		return replay.Result{}, constants.ErrAuditDatabaseMismatch
	}

	result, err := operation(ctx, auditDB, db, options.Request)
	if err != nil {
		return replay.Result{}, constants.ErrReplay
	}

	return result, nil
}
