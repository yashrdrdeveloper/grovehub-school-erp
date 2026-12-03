package strategies

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// @Strategy
type Effect interface {
	Prepare(ctx context.Context, actor principal.Principal, request entity.ApprovalRequest) (func(context.Context) error, error)
}
