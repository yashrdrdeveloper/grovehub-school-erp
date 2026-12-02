package cancel

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error)
}
