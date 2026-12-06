package impl

import (
	"context"
	"log/slog"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/bootstrap/workers"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
)

type invitationTask struct {
	worker invitation.WorkerRunner
	logger *slog.Logger
}

var _ workers.Task = (*invitationTask)(nil)

func (module *runtime) startWorkers(parent context.Context, worker invitation.WorkerRunner) {
	module.worker = workers.Start(parent, &invitationTask{worker: worker, logger: module.logger})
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
