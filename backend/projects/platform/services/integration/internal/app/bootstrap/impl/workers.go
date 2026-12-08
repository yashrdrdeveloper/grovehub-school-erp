package impl

import (
	"context"
	"time"

	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
)

func (module *runtime) Start(parent context.Context) error {
	module.startOnce.Do(func() {
		if !module.renewalEnabled {
			module.done = make(chan struct{})
			close(module.done)
			return
		}
		ctx, cancel := context.WithCancel(parent)
		module.stop = cancel
		module.done = make(chan struct{})
		go module.renewWatches(ctx)
	})
	return nil
}

func (module *runtime) renewWatches(ctx context.Context) {
	defer close(module.done)
	for ctx.Err() == nil {
		renewalCtx, stopRenewal := context.WithTimeout(ctx, bootstrapconstants.WatchRenewalTimeout)
		if err := module.connections.RenewExpiring(renewalCtx); err != nil && ctx.Err() == nil {
			module.logger.Warn(bootstrapconstants.WatchRenewalIncompleteMessage)
		}
		stopRenewal()
		timer := time.NewTimer(bootstrapconstants.WatchRenewalInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
