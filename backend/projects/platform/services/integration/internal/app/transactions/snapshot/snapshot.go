package snapshot

import (
	"context"
	"time"
)

// ReadOnly runs callback inside one read-only, repeatable-read transaction.
type ReadOnly interface {
	Run(context.Context, func(context.Context, time.Time) error) error
}
