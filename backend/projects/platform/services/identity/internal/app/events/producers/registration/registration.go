package registration

import (
	"context"
	"errors"
	"time"
)

var ErrUnavailable = errors.New("registration event producer unavailable")

type Registration struct {
	TenantID  string
	ActorID   string
	AccountID string
	PersonGID string
	EventID   string
	At        time.Time
}

type Producer interface {
	Enqueue(ctx context.Context, registration Registration) error
}
