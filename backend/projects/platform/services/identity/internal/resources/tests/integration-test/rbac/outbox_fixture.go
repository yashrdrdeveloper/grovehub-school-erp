package rbac_test

import (
	"context"
	"errors"

	"grovehub/services/infrastructure/client/messaging"
)

var errInjectedOutbox = errors.New("injected approval outbox failure")

type failingOutbox struct{}

func (failingOutbox) Enqueue(context.Context, messaging.Event) error {
	return errInjectedOutbox
}
