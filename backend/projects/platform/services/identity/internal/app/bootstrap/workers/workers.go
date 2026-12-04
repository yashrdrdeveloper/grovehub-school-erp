package workers

import (
	"context"
	"sync"

	"grovehub/libs/core/utils"
)

// Task is a cancellable long-running worker.
type Task interface {
	Run(ctx context.Context)
}

type Handle interface {
	Close()
}

type handle struct {
	cancel context.CancelFunc
	done   chan struct{}
	once   sync.Once
}

// Start owns cancellation and waits for the worker to exit on Close.
func Start(parent context.Context, task Task) Handle {
	if utils.IsNull(parent) || utils.IsNull(task) {
		return &handle{}
	}
	ctx, cancel := context.WithCancel(parent)
	result := &handle{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(result.done)
		task.Run(ctx)
	}()
	return result
}

func (worker *handle) Close() {
	if utils.IsNull(worker) {
		return
	}
	worker.once.Do(func() {
		if utils.IsNotNull(worker.cancel) {
			worker.cancel()
		}
		if utils.IsNotNull(worker.done) {
			<-worker.done
		}
	})
}
