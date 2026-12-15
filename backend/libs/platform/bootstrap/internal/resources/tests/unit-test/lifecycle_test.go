package bootstrap_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"grovehub/libs/platform/bootstrap"
)

type lifecycleTestRuntime struct {
	name             string
	closed           *[]string
	startErr         error
	closeErr         error
	cancelAfterClose context.CancelFunc
}

func (*lifecycleTestRuntime) Routes() bootstrap.Routes { return nil }
func (r *lifecycleTestRuntime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	if err := workers.Err(); err != nil {
		return err
	}
	return r.startErr
}
func (*lifecycleTestRuntime) Ready(context.Context) error { return nil }
func (r *lifecycleTestRuntime) Close(context.Context) error {
	*r.closed = append(*r.closed, r.name)
	if r.cancelAfterClose != nil {
		r.cancelAfterClose()
	}
	return r.closeErr
}

func TestBuildAllValidatesBeforeConstruction(t *testing.T) {
	called := false
	_, err := bootstrap.BuildAll(context.Background(), []bootstrap.Entry{
		{Name: "first", Build: func(context.Context) (bootstrap.Runtime, error) { called = true; return nil, nil }},
		{Name: "first", Build: func(context.Context) (bootstrap.Runtime, error) { return nil, nil }},
	})
	if !errors.Is(err, bootstrap.ErrDuplicateService) || called {
		t.Fatalf("duplicate registration err=%v called=%v", err, called)
	}
	if _, err := bootstrap.BuildAll(context.Background(), []bootstrap.Entry{{Name: "missing"}}); err == nil {
		t.Fatal("missing builder accepted")
	}
}

func TestBuildAllTransfersPartialConstructionOwnershipToCaller(t *testing.T) {
	var closed []string
	failure := errors.New("build failure")
	runtimes, err := bootstrap.BuildAll(context.Background(), []bootstrap.Entry{
		{Name: "first", Build: func(context.Context) (bootstrap.Runtime, error) {
			return &lifecycleTestRuntime{name: "first", closed: &closed}, nil
		}},
		{Name: "second", Build: func(context.Context) (bootstrap.Runtime, error) {
			return &lifecycleTestRuntime{name: "second", closed: &closed}, failure
		}},
	})
	if !errors.Is(err, failure) || len(runtimes) != 2 || len(closed) != 0 {
		t.Fatalf("err=%v closed=%v", err, closed)
	}
	if err := bootstrap.CloseAll(context.Background(), runtimes); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(closed, []string{"second", "first"}) {
		t.Fatalf("close order=%v", closed)
	}
}

func TestBuildAllRejectsTypedNilRuntime(t *testing.T) {
	var runtime *lifecycleTestRuntime
	_, err := bootstrap.BuildAll(context.Background(), []bootstrap.Entry{{
		Name: "nil", Build: func(context.Context) (bootstrap.Runtime, error) { return runtime, nil },
	}})
	if err == nil {
		t.Fatal("typed nil runtime accepted")
	}
}

func TestStartFailurePreservesServiceIndexAndCloseAllReverses(t *testing.T) {
	var closed []string
	failure := errors.New("start failure")
	runtimes := []bootstrap.Runtime{
		&lifecycleTestRuntime{name: "first", closed: &closed},
		&lifecycleTestRuntime{name: "second", closed: &closed, startErr: failure},
		&lifecycleTestRuntime{name: "third", closed: &closed},
	}
	if err := bootstrap.StartAll(context.Background(), context.Background(), runtimes); !errors.Is(err, failure) {
		t.Fatalf("start error=%v", err)
	}
	if err := bootstrap.CloseAll(context.Background(), runtimes); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(closed, []string{"third", "second", "first"}) {
		t.Fatalf("close order=%v", closed)
	}
}

func TestCloseAllStopsAtDependentFailure(t *testing.T) {
	var closed []string
	failure := errors.New("audit did not stop")
	runtimes := []bootstrap.Runtime{
		&lifecycleTestRuntime{name: "infrastructure", closed: &closed},
		&lifecycleTestRuntime{name: "identity", closed: &closed},
		&lifecycleTestRuntime{name: "audit", closed: &closed, closeErr: failure},
	}
	err := bootstrap.CloseAll(context.Background(), runtimes)
	if !errors.Is(err, failure) || !strings.Contains(err.Error(), "runtime 2") {
		t.Fatalf("shutdown error=%v", err)
	}
	if !reflect.DeepEqual(closed, []string{"audit"}) {
		t.Fatalf("dependencies closed after Audit failed: %v", closed)
	}
}

func TestCloseAllStopsWhenShutdownContextExpires(t *testing.T) {
	var closed []string
	ctx, cancel := context.WithCancel(context.Background())
	runtimes := []bootstrap.Runtime{
		&lifecycleTestRuntime{name: "infrastructure", closed: &closed},
		&lifecycleTestRuntime{name: "audit", closed: &closed, cancelAfterClose: cancel},
	}
	err := bootstrap.CloseAll(ctx, runtimes)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("shutdown cancellation=%v", err)
	}
	if !reflect.DeepEqual(closed, []string{"audit"}) {
		t.Fatalf("shutdown continued after deadline: %v", closed)
	}
}

func TestCloseAllSkipsNilAndTypedNilRuntimes(t *testing.T) {
	var closed []string
	var typedNil *lifecycleTestRuntime
	err := bootstrap.CloseAll(context.Background(), []bootstrap.Runtime{
		&lifecycleTestRuntime{name: "registry", closed: &closed}, nil, typedNil,
	})
	if err != nil || !reflect.DeepEqual(closed, []string{"registry"}) {
		t.Fatalf("error=%v closed=%v", err, closed)
	}
}

func TestCloseAllRejectsNilAndExpiredContext(t *testing.T) {
	var closed []string
	runtime := &lifecycleTestRuntime{name: "audit", closed: &closed}
	if err := bootstrap.CloseAll(nil, []bootstrap.Runtime{runtime}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := bootstrap.CloseAll(ctx, []bootstrap.Runtime{runtime}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expired shutdown context=%v", err)
	}
	if len(closed) != 0 {
		t.Fatalf("runtime close started after cancellation: %v", closed)
	}
}

func TestStartAllHonorsStartupCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var closed []string
	if err := bootstrap.StartAll(ctx, context.Background(), []bootstrap.Runtime{&lifecycleTestRuntime{name: "stopped", closed: &closed}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup cancellation=%v", err)
	}
}

type contextCaptureRuntime struct{ startup, workers context.Context }

func (*contextCaptureRuntime) Routes() bootstrap.Routes { return nil }
func (r *contextCaptureRuntime) Start(startup, workers context.Context) error {
	r.startup, r.workers = startup, workers
	return nil
}
func (*contextCaptureRuntime) Ready(context.Context) error { return nil }
func (*contextCaptureRuntime) Close(context.Context) error { return nil }

func TestStartAllSeparatesStartupAndWorkerContexts(t *testing.T) {
	startup, cancelStartup := context.WithCancel(context.Background())
	workers, cancelWorkers := context.WithCancel(context.Background())
	defer cancelWorkers()
	runtime := &contextCaptureRuntime{}
	if err := bootstrap.StartAll(startup, workers, []bootstrap.Runtime{runtime}); err != nil {
		t.Fatal(err)
	}
	cancelStartup()
	if runtime.startup.Err() == nil || !errors.Is(runtime.startup.Err(), context.Canceled) {
		t.Fatal("startup context remained active")
	}
	if runtime.workers.Err() != nil {
		t.Fatal("worker lifetime was canceled with startup")
	}
}
