package impl

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher/internal/src/server"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type runtime struct {
	server   server.Server
	runtimes []platformbootstrap.Runtime
	started  *atomic.Bool
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (r *runtime) Start(startup, workers context.Context) error {
	if startup == nil || workers == nil {
		return platformbootstrap.ErrContextRequired
	}
	if err := startup.Err(); err != nil {
		return err
	}
	if err := r.server.Bind(); err != nil {
		return err
	}
	if err := platformbootstrap.StartAll(startup, workers, r.runtimes); err != nil {
		return errors.Join(err, platformbootstrap.CloseAll(context.Background(), r.runtimes), r.server.Close())
	}
	r.started.Store(true)
	return nil
}

func (r *runtime) Serve(ctx context.Context) error {
	if !r.started.Load() {
		return platformbootstrap.ErrNotStarted
	}
	defer r.started.Store(false)
	return r.server.Run(ctx)
}

func (r *runtime) Ready(ctx context.Context) error {
	if !r.started.Load() {
		return platformbootstrap.ErrNotStarted
	}
	return platformbootstrap.ReadyAll(ctx, r.runtimes)
}

func (r *runtime) Close(ctx context.Context) error {
	if ctx == nil {
		return platformbootstrap.ErrContextRequired
	}
	r.started.Store(false)
	return errors.Join(r.server.Close(), platformbootstrap.CloseAll(ctx, r.runtimes))
}
