package impl

import (
	"context"
	"time"

	"grovehub/services/identity/internal/app/bootstrap/constants"
)

// invitationRunner is the narrow worker contract consumed by runtime.
type invitationRunner interface {
	RunOnce(context.Context) (bool, error)
}

func (module *runtime) startWorkers(worker invitationRunner) {
	if worker == nil {
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	module.stop = stop
	module.done = make(chan struct{})
	go module.runWorker(ctx, worker)
}

func (module *runtime) runWorker(ctx context.Context, worker invitationRunner) {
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
