package impl_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"grovehub/launcher/internal/src/bootstrap/helpers"
	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
)

func TestCleanupAfterBuildFailurePreservesConstructionErrorAfterSuccessfulCleanup(t *testing.T) {
	constructionFailure := errors.New("construction failed")
	cleanup := &helpers.Cleanup{}
	var calls int
	if err := cleanup.AddContext(func(context.Context) error {
		calls++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	err := bootstrapimpl.CleanupAfterBuildFailure(cleanup, constructionFailure, time.Second)
	if !errors.Is(err, constructionFailure) {
		t.Fatalf("rollback error=%v", err)
	}
	if calls != 1 {
		t.Fatalf("cleanup callback calls=%d", calls)
	}
}

func TestCleanupAfterBuildFailurePreservesConstructionAndCleanupErrors(t *testing.T) {
	constructionFailure := errors.New("construction failed")
	cleanupFailure := errors.New("resource cleanup failed")
	cleanup := &helpers.Cleanup{}
	if err := cleanup.AddContext(func(context.Context) error { return cleanupFailure }); err != nil {
		t.Fatal(err)
	}
	err := bootstrapimpl.CleanupAfterBuildFailure(cleanup, constructionFailure, time.Second)
	if !errors.Is(err, constructionFailure) || !errors.Is(err, cleanupFailure) {
		t.Fatalf("rollback error=%v", err)
	}
}

func TestCleanupAfterBuildFailureUsesIndependentBoundedWaitAndRunsOnce(t *testing.T) {
	constructionCtx, cancelConstruction := context.WithCancel(context.Background())
	cancelConstruction()
	if !errors.Is(constructionCtx.Err(), context.Canceled) {
		t.Fatal("construction context was not canceled")
	}

	constructionFailure := errors.New("construction canceled")
	cleanup := &helpers.Cleanup{}
	started := make(chan struct{})
	release := make(chan struct{})
	var calls int
	if err := cleanup.AddContext(func(context.Context) error {
		calls++
		close(started)
		<-release // Deliberately ignore cleanup cancellation until the test releases it.
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)
	go func() {
		result <- bootstrapimpl.CleanupAfterBuildFailure(cleanup, constructionFailure, 20*time.Millisecond)
	}()
	<-started
	err := <-result
	if !errors.Is(err, constructionFailure) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("bounded rollback error=%v", err)
	}
	close(release)
	if err := cleanup.CloseContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("cleanup callback calls=%d", calls)
	}
}
