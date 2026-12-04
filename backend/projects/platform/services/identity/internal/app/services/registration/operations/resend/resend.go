package resend

import (
	"context"

	"grovehub/services/identity/internal/app/repository/accountrole"
)

// Operation is the stable use-case contract; implementation lives in impl/.
type Operation interface {
	Execute(ctx context.Context, accountID string) error
}

// ApprovedSender queues a setup invitation for a reviewed role assignment.
type ApprovedSender interface {
	Queue(ctx context.Context, tenantID string, assignment accountrole.Assignment) error
}
