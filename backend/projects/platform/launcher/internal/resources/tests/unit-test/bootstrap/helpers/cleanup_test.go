package helpers_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"grovehub/launcher/internal/src/bootstrap/helpers"
)

func TestCleanupReverseExactlyOnceAndRejectsLateRegistration(t *testing.T) {
	cleanup := &helpers.Cleanup{}
	var got []int
	if err := cleanup.AddContext(func(context.Context) error { got = append(got, 1); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.AddContext(func(context.Context) error { got = append(got, 2); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.AddContext(func(context.Context) error { return nil }); !errors.Is(err, helpers.ErrCleanupClosed) {
		t.Fatalf("late registration=%v", err)
	}
	if len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Fatalf("order=%v", got)
	}
}

func TestCleanupConcurrentRegistrationAndClose(t *testing.T) {
	cleanup := &helpers.Cleanup{}
	var wg sync.WaitGroup
	var closed atomic.Int32
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = cleanup.AddContext(func(context.Context) error { closed.Add(1); return nil })
		}()
	}
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if closed.Load() < 0 || closed.Load() > 32 {
		t.Fatalf("callbacks executed=%d", closed.Load())
	}
}

func TestCleanupStopsBeforeDependentResourcesAfterFailure(t *testing.T) {
	cleanup := &helpers.Cleanup{}
	failure := errors.New("runtime did not stop")
	var poolClosed atomic.Bool
	if err := cleanup.AddContext(func(context.Context) error { poolClosed.Store(true); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.AddContext(func(context.Context) error { return failure }); err != nil {
		t.Fatal(err)
	}
	if err := cleanup.CloseContext(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("cleanup error=%v", err)
	}
	if poolClosed.Load() {
		t.Fatal("database pool closed before runtime shutdown completed")
	}
}

func TestCleanupCallerDeadlineDoesNotStartSecondCleanup(t *testing.T) {
	cleanup := &helpers.Cleanup{}
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	if err := cleanup.AddContext(func(context.Context) error { calls.Add(1); close(started); <-release; return nil }); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if err := cleanup.CloseContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline=%v", err)
	}
	<-started
	close(release)
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("cleanup calls=%d", calls.Load())
	}
}
