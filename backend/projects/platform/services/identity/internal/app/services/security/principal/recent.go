package principal

import (
	"context"
	"time"
)

func Recent(ctx context.Context, maxAge time.Duration) error {
	principal, err := Require(ctx)
	if err != nil {
		return err
	}
	if principal.AuthenticatedAt.IsZero() || time.Since(principal.AuthenticatedAt) > maxAge {
		return ErrRecentAuthenticationRequired
	}
	return nil
}
