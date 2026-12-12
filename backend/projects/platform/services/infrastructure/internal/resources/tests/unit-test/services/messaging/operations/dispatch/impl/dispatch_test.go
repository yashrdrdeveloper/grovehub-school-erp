package impl_test

import (
	"context"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/dispatch/impl"
	"testing"
)

func TestDispatchRejectsMissingDependencies(t *testing.T) {
	operation := &serviceimpl.Dispatcher{}
	if err := operation.Dispatch(context.Background()); err == nil {
		t.Fatal("Dispatch accepted missing dependencies")
	}
	operation.Run(context.Background(), 0)
}

func TestDispatchRunAcceptsNilReceiverAndContext(t *testing.T) {
	var operation *serviceimpl.Dispatcher
	operation.Run(nil, 0)
}
