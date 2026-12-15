package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/launcher/internal/src/bootstrap/helpers"
)

// CleanupAfterBuildFailure rolls back resources on a context independent from
// construction and bounds how long the builder waits for cleanup to finish.
func CleanupAfterBuildFailure(cleanup *helpers.Cleanup, cause error, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return errors.Join(cause, cleanup.CloseContext(ctx))
}
