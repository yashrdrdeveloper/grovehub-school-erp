package transition

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// Mutation is evaluated against a locked request in the same transaction.
type Mutation func(ctx context.Context, actor principal.Principal, current entity.ApprovalRequest) (entity.ApprovalRequest, error)

type Runner interface {
	Run(ctx context.Context, requestID string, mutation Mutation) (entity.ApprovalRequest, error)
}
