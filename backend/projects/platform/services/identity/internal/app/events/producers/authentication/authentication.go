package authentication

import (
	"context"
	"errors"
)

var ErrUnavailable = errors.New("authentication audit producer unavailable")

// Recorder publishes authentication activities through the caller's transaction.
type Recorder interface {
	Record(ctx context.Context, tenantID string, accountID string, operation string) error
	RecordRejectedLogin(ctx context.Context, tenantID string, accountID string) error
}
