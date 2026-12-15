package impl

import (
	"context"
	"log/slog"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/bootstrap/constants"

	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
)

type invitationTask struct {
	worker invitation.WorkerRunner
	logger *slog.Logger
}

func newInvitationTask(worker invitation.WorkerRunner, logger *slog.Logger) func(context.Context) {
	return (&invitationTask{worker: worker, logger: logger}).Run
}

func (task *invitationTask) Run(ctx context.Context) {
	if utils.IsNull(ctx) || utils.IsNull(task) || utils.IsNull(task.worker) {
		return
	}
	logger := task.logger
	if utils.IsNull(logger) {
		logger = slog.Default()
	}
	ticker := time.NewTicker(constants.InvitationPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, constants.InvitationRunTimeout)
			_, err := task.worker.RunOnce(runCtx)
			cancel()
			if err != nil && ctx.Err() == nil {
				logger.Warn(constants.InvitationDeliveryWarning)
			}
		}
	}
}
