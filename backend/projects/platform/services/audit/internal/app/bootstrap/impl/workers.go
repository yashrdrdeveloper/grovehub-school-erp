package impl

import "context"

// worker is the lifecycle contract for long-running Audit background operations.
// Each worker owns its loop; runtime owns cancellation and joining.
type worker interface {
	Run(context.Context)
}

func (module *runtime) startWorkers(parent context.Context, tasks ...worker) {
	ctx, stop := context.WithCancel(parent)
	module.stop = stop

	module.wait.Add(len(tasks))
	for _, task := range tasks {
		go func(task worker) {
			defer module.wait.Done()
			task.Run(ctx)
		}(task)
	}
}
