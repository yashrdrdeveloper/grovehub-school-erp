package visibility

import (
	"context"

	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
)

// Runner resolves live actor visibility and runs the read under the authority lock.
type Runner interface {
	Run(ctx context.Context, operation func(context.Context, repo.Visibility) error) error
}
