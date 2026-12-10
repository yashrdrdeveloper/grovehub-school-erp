package cutover

import "context"

// Gate checks live tenant execution and recent authentication.
type Gate interface {
	Configured(ctx context.Context) bool
	Require(ctx context.Context) error
}
