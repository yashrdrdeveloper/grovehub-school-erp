package bootstrap_test

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	helpers "grovehub/libs/platform/bootstrap"
)

func TestWorkersLifecycle(t *testing.T) {
	var workers helpers.Workers
	started, stopped := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	task := func(ctx context.Context) {
		count.Add(1)
		close(started)
		<-ctx.Done()
		close(stopped)
	}
	if err := workers.Start(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := workers.Start(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	releaseErr := errors.New("release failed")
	var releases atomic.Int32
	release := func() error { releases.Add(1); return releaseErr }
	for range 2 {
		if err := workers.Close(context.Background(), release); !errors.Is(err, releaseErr) {
			t.Fatal(err)
		}
	}
	<-stopped
	if count.Load() != 1 || releases.Load() != 1 {
		t.Fatal("duplicate worker or release")
	}
	if err := workers.Start(context.Background(), task); !errors.Is(err, helpers.ErrClosed) {
		t.Fatal(err)
	}
}

func TestWorkersPreconditions(t *testing.T) {
	var workers helpers.Workers
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := workers.Start(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := workers.Start(nil); !errors.Is(err, helpers.ErrContextRequired) {
		t.Fatal(err)
	}
	if err := workers.Start(context.Background(), func(context.Context) {}, nil); !errors.Is(err, helpers.ErrContextRequired) {
		t.Fatal(err)
	}
	var released atomic.Int32
	if err := workers.Close(context.Background(), func() error { released.Add(1); return nil }); err != nil {
		t.Fatal(err)
	}
	if released.Load() != 1 {
		t.Fatal("missing release")
	}
	if err := workers.Start(context.Background()); !errors.Is(err, helpers.ErrClosed) {
		t.Fatal(err)
	}
}

func TestWorkersBoundedClose(t *testing.T) {
	var workers helpers.Workers
	started, unblock := make(chan struct{}), make(chan struct{})
	if err := workers.Start(context.Background(), func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		<-unblock
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := workers.Close(ctx, nil)
	close(unblock)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if err := workers.Close(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestWorkersConcurrentLifecycle(t *testing.T) {
	var workers helpers.Workers
	var calls atomic.Int32
	task := func(ctx context.Context) { calls.Add(1); <-ctx.Done() }
	var group sync.WaitGroup
	for range 20 {
		group.Add(1)
		go func() { defer group.Done(); _ = workers.Start(context.Background(), task) }()
	}
	group.Wait()
	for range 20 {
		group.Add(1)
		go func() { defer group.Done(); _ = workers.Close(context.Background(), nil) }()
	}
	group.Wait()
	if calls.Load() != 1 {
		t.Fatal("expected one worker")
	}
}

func TestWorkersReportUnexpectedTermination(t *testing.T) {
	var workers helpers.Workers
	stopped := make(chan struct{})
	if err := workers.Start(context.Background(), func(context.Context) { close(stopped) }); err != nil {
		t.Fatal(err)
	}
	<-stopped
	deadline, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for {
		err := workers.Ready(deadline, true)
		if errors.Is(err, helpers.ErrWorkerStopped) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if deadline.Err() != nil {
			t.Fatal(deadline.Err())
		}
		runtime.Gosched()
	}
	if err := workers.Close(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if err := workers.Ready(context.Background(), true); !errors.Is(err, helpers.ErrClosed) {
		t.Fatal(err)
	}
}

func TestWorkersReadinessBeforeStartAndAfterCancellation(t *testing.T) {
	var workers helpers.Workers
	live := context.Background()
	if err := workers.Ready(live, true); !errors.Is(err, helpers.ErrNotStarted) {
		t.Fatalf("required before start: %v", err)
	}
	if err := workers.Ready(live, false); err != nil {
		t.Fatalf("optional before start: %v", err)
	}
	parent, cancel := context.WithCancel(live)
	if err := workers.Start(parent, func(ctx context.Context) { <-ctx.Done() }); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := workers.Ready(live, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled readiness: %v", err)
	}
	if err := workers.Start(live); !errors.Is(err, context.Canceled) {
		t.Fatalf("restart after cancellation: %v", err)
	}
	if err := workers.Close(live, nil); err != nil {
		t.Fatal(err)
	}
}
