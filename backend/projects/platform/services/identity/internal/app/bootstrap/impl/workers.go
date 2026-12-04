package impl

import (
	"context"
	"time"

	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
)

func (module *runtime) startWorkers(worker invitation.WorkerRunner) {
	ctx, stop := context.WithCancel(context.Background())
	module.stop = stop
	module.done = make(chan struct{})
	go module.runWorker(ctx, worker)
}

func (module *runtime) runWorker(ctx context.Context, worker invitation.WorkerRunner) {
	defer close(module.done)

	ticker := time.NewTicker(constants.InvitationPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, constants.InvitationRunTimeout)
			_, err := worker.RunOnce(runCtx)
			cancel()
			if err != nil {
				module.logger.Warn(constants.InvitationDeliveryWarning)
			}
		}
	}
}
