package impl

import (
	"context"
	"errors"
	"sync"
)

var ErrContextRequired = errors.New("a live context is required")
var ErrNotStarted = errors.New("runtime workers have not started")
var ErrClosed = errors.New("runtime is closed")
var ErrWorkerStopped = errors.New("runtime worker stopped unexpectedly")

// Workers owns the tasks started by this service runtime.
type Workers struct {
	mu        sync.Mutex
	running   context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	closing   chan struct{}
	closeErr  error
	workerErr error
}

func (w *Workers) Start(ctx context.Context, tasks ...func(context.Context)) error {
	if ctx == nil {
		return ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closing != nil {
		return ErrClosed
	}
	if w.done != nil {
		if w.workerErr != nil {
			return w.workerErr
		}
		return w.running.Err()
	}
	for _, task := range tasks {
		if task == nil {
			return ErrContextRequired
		}
	}
	child, cancel := context.WithCancel(ctx)
	w.running = child
	w.cancel = cancel
	w.done = make(chan struct{})
	done := w.done
	var wait sync.WaitGroup
	wait.Add(len(tasks))
	for _, task := range tasks {
		go func(task func(context.Context)) {
			defer wait.Done()
			task(child)
			w.mu.Lock()
			if child.Err() == nil && w.workerErr == nil {
				w.workerErr = ErrWorkerStopped
			}
			w.mu.Unlock()
		}(task)
	}
	go func() { wait.Wait(); close(done) }()
	return nil
}

// Close cancels tasks and joins them within the caller's deadline. Cleanup
// continues after a timeout and subsequent calls wait for the same result.
func (w *Workers) Close(ctx context.Context, release func() error) error {
	if ctx == nil {
		return ErrContextRequired
	}
	w.mu.Lock()
	if w.closing == nil {
		w.closing = make(chan struct{})
		if w.cancel != nil {
			w.cancel()
		}
		done, closing := w.done, w.closing
		go func() {
			if done != nil {
				<-done
			}
			var err error
			if release != nil {
				err = release()
			}
			w.mu.Lock()
			w.closeErr = err
			close(closing)
			w.mu.Unlock()
		}()
	}
	closing := w.closing
	w.mu.Unlock()
	select {
	case <-closing:
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Ready reports unexpected worker termination and terminal shutdown.
func (w *Workers) Ready(ctx context.Context, required bool) error {
	if ctx == nil {
		return ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closing != nil {
		return ErrClosed
	}
	if w.workerErr != nil {
		return w.workerErr
	}
	if w.running != nil {
		return w.running.Err()
	}
	if required {
		return ErrNotStarted
	}
	return nil
}
