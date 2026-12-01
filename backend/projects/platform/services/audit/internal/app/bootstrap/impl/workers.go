package impl

import "context"

// worker is the lifecycle contract for long-running Audit background operations.
// Each worker owns its loop; runtime owns cancellation and joining.
type worker interface {
	Run(context.Context)
}

func (module *runtime) startWorkers(workers ...worker) {
	ctx, stop := context.WithCancel(context.Background())
	module.stop = stop

	module.wait.Add(len(workers))
	for _, task := range workers {
		go func(task worker) {
			defer module.wait.Done()
			task.Run(ctx)
		}(task)
	}
}
