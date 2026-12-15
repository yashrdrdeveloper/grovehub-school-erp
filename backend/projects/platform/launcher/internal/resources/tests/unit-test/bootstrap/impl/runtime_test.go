package impl_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"grovehub/launcher/internal/src/bootstrap"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	"grovehub/launcher/internal/src/server"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type lifecycleServer struct {
	bindErr, serveErr error
	binds, closes     atomic.Int32
}

func (s *lifecycleServer) Bind() error               { s.binds.Add(1); return s.bindErr }
func (s *lifecycleServer) Run(context.Context) error { return s.serveErr }
func (s *lifecycleServer) Close() error              { s.closes.Add(1); return nil }

var _ server.Server = (*lifecycleServer)(nil)

type lifecycleService struct {
	closed   *atomic.Int32
	closeErr error
}

func (lifecycleService) Routes() platformbootstrap.Routes { return nil }
func (lifecycleService) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return workers.Err()
}
func (lifecycleService) Ready(context.Context) error   { return nil }
func (s lifecycleService) Close(context.Context) error { s.closed.Add(1); return s.closeErr }

type lifecycleBuilder struct{ runtime bootstrap.Runtime }

func (b lifecycleBuilder) Build(context.Context) (bootstrap.Runtime, error) { return b.runtime, nil }

func TestRuntimeTerminalStateAndRepeatedClose(t *testing.T) {
	server := &lifecycleServer{}
	cleanup := &helpers.Cleanup{}
	var released atomic.Int32
	if err := cleanup.AddContext(func(context.Context) error { released.Add(1); return nil }); err != nil {
		t.Fatal(err)
	}
	r := bootstrapimpl.NewRuntime(server, cleanup, nil, &atomic.Bool{}, &atomic.Bool{})
	if err := r.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background(), context.Background()); !errors.Is(err, platformbootstrap.ErrClosed) {
		t.Fatalf("start after close=%v", err)
	}
	if released.Load() != 1 || server.closes.Load() != 1 || server.binds.Load() != 0 {
		t.Fatalf("released=%d closes=%d binds=%d", released.Load(), server.closes.Load(), server.binds.Load())
	}
}

func TestRuntimeBindFailureStillReleasesOwnedResources(t *testing.T) {
	failure := errors.New("bind failure")
	server := &lifecycleServer{bindErr: failure}
	cleanup := &helpers.Cleanup{}
	var released atomic.Int32
	_ = cleanup.AddContext(func(context.Context) error { released.Add(1); return nil })
	r := bootstrapimpl.NewRuntime(server, cleanup, nil, &atomic.Bool{}, &atomic.Bool{})
	if err := r.Start(context.Background(), context.Background()); !errors.Is(err, failure) {
		t.Fatalf("start error=%v", err)
	}
	if err := r.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if released.Load() != 1 {
		t.Fatalf("resource release count=%d", released.Load())
	}
}

func TestRuntimeCleanupProtectsServiceDependenciesAndDatabasePools(t *testing.T) {
	failure := errors.New("Audit runtime did not stop")
	var infrastructureClosed, auditClosed atomic.Int32
	var poolClosed atomic.Bool
	runtimes := []platformbootstrap.Runtime{
		lifecycleService{closed: &infrastructureClosed},
		lifecycleService{closed: &auditClosed, closeErr: failure},
	}
	cleanup := &helpers.Cleanup{}
	if err := cleanup.AddContext(func(context.Context) error { poolClosed.Store(true); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.AddContext(func(ctx context.Context) error { return platformbootstrap.CloseAll(ctx, runtimes) }); err != nil {
		t.Fatal(err)
	}
	r := bootstrapimpl.NewRuntime(&lifecycleServer{}, cleanup, runtimes, &atomic.Bool{}, &atomic.Bool{})
	if err := r.Close(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("runtime shutdown error=%v", err)
	}
	if auditClosed.Load() != 1 || infrastructureClosed.Load() != 0 || poolClosed.Load() {
		t.Fatalf("Audit closed=%d Infrastructure closed=%d pool closed=%v", auditClosed.Load(), infrastructureClosed.Load(), poolClosed.Load())
	}
}

func TestRunCleansUpAfterCanceledStartupAndUnexpectedServeFailure(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ctx      context.Context
		serveErr error
	}{{"canceled startup", canceledContext(), nil}, {"serve failure", context.Background(), errors.New("serve failure")}} {
		t.Run(tc.name, func(t *testing.T) {
			server := &lifecycleServer{serveErr: tc.serveErr}
			cleanup := &helpers.Cleanup{}
			var released, serviceClosed atomic.Int32
			_ = cleanup.AddContext(func(context.Context) error { released.Add(1); return nil })
			var runtimes []platformbootstrap.Runtime
			if tc.name == "canceled startup" {
				runtimes = []platformbootstrap.Runtime{lifecycleService{closed: &serviceClosed}}
			}
			_ = cleanup.AddContext(func(ctx context.Context) error { return platformbootstrap.CloseAll(ctx, runtimes) })
			r := bootstrapimpl.NewRuntime(server, cleanup, runtimes, &atomic.Bool{}, &atomic.Bool{})
			err := bootstrapimpl.Run(tc.ctx, lifecycleBuilder{runtime: r})
			if tc.serveErr != nil && !errors.Is(err, tc.serveErr) {
				t.Fatalf("serve failure lost: %v", err)
			}
			if tc.ctx.Err() != nil && !errors.Is(err, tc.ctx.Err()) {
				t.Fatalf("startup cancellation lost: %v", err)
			}
			if released.Load() != 1 {
				t.Fatalf("cleanup count=%d", released.Load())
			}
			if tc.name == "canceled startup" && serviceClosed.Load() != 1 {
				t.Fatalf("service close count=%d", serviceClosed.Load())
			}
		})
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
