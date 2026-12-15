package impl

import (
	"context"
	"errors"
	"sync"

	"sync/atomic"

	"grovehub/launcher/internal/src/bootstrap"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/server"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type runtime struct {
	server    server.Server
	cleanup   *helpers.Cleanup
	runtimes  []platformbootstrap.Runtime
	draining  *atomic.Bool
	started   *atomic.Bool
	mu        sync.Mutex
	state     uint8
	startDone chan struct{}
	closeDone chan struct{}
	closeErr  error
}

var _ bootstrap.Runtime = (*runtime)(nil)

func NewRuntime(server server.Server, cleanup *helpers.Cleanup, runtimes []platformbootstrap.Runtime, draining, started *atomic.Bool) bootstrap.Runtime {
	return &runtime{server: server, cleanup: cleanup, runtimes: runtimes, draining: draining, started: started}
}

func (r *runtime) Start(ctx context.Context, workerCtx context.Context) error {
	r.mu.Lock()
	if r.state != 0 {
		r.mu.Unlock()
		return platformbootstrap.ErrClosed
	}
	r.state = 1
	r.startDone = make(chan struct{})
	r.mu.Unlock()
	startSucceeded := false
	defer func() {
		if !startSucceeded {
			r.mu.Lock()
			if r.state == 1 {
				r.state = 4
			}
			r.mu.Unlock()
		}
		close(r.startDone)
	}()
	if ctx == nil || workerCtx == nil {
		return errors.New("startup and worker contexts required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.server.Bind(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := platformbootstrap.StartAll(ctx, workerCtx, r.runtimes); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	if r.state == 5 {
		r.mu.Unlock()
		return platformbootstrap.ErrClosed
	}
	r.started.Store(true)
	r.state = 2
	r.mu.Unlock()
	startSucceeded = true
	return nil
}
func (r *runtime) Serve(ctx context.Context) error {
	r.mu.Lock()
	if r.state != 2 {
		r.mu.Unlock()
		return platformbootstrap.ErrNotStarted
	}
	r.state = 3
	r.mu.Unlock()
	defer r.draining.Store(true)
	err := r.server.Run(ctx)
	r.mu.Lock()
	if r.state == 3 {
		r.state = 4
	}
	r.mu.Unlock()
	return err
}
func (r *runtime) Ready(ctx context.Context) error {
	if !r.started.Load() || r.draining.Load() {
		return platformbootstrap.ErrNotStarted
	}
	return platformbootstrap.ReadyAll(ctx, r.runtimes)
}
func (r *runtime) Close(ctx context.Context) error {
	r.mu.Lock()
	if ctx == nil {
		r.mu.Unlock()
		return errors.New("shutdown context required")
	}
	if r.state == 1 {
		started := r.startDone
		r.mu.Unlock()
		select {
		case <-started:
			return r.Close(ctx)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if r.state == 5 {
		done := r.closeDone
		r.mu.Unlock()
		select {
		case <-done:
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.closeErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	r.state = 5
	r.closeDone = make(chan struct{})
	done := r.closeDone
	r.mu.Unlock()
	r.draining.Store(true)
	r.started.Store(false)
	err := errors.Join(r.server.Close(), r.cleanup.CloseContext(ctx))
	r.mu.Lock()
	r.closeErr = err
	close(done)
	r.mu.Unlock()
	return err
}
