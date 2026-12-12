package impl_test

import (
	"context"
	"testing"

	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/watch/impl"
)

func TestWatchOperationRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.WatchOperation{}
	if _, err := operation.Watch(context.Background(), "tenant", "connection"); err == nil {
		t.Fatal("Watch accepted a missing strategy")
	}
	if err := operation.ProcessPush(context.Background(), gmail.PushNotification{}); err == nil {
		t.Fatal("ProcessPush accepted a missing strategy")
	}
	if err := operation.RenewExpiring(context.Background()); err == nil {
		t.Fatal("RenewExpiring accepted a missing strategy")
	}
}
