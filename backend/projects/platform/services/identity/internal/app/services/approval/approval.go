package approval

import (
	"context"
	coresearch "grovehub/libs/core/search"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

type Reader interface {
	History(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error)
	Inbox(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error)
	PendingCount(ctx context.Context) (int64, error)
	Detail(ctx context.Context, requestID string) (dto.Detail, error)
}

// Service manages requests and decisions, not resource effects.
// Only registered typed intents are accepted.
type Service interface {
	CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error)
	CreatePermissions(ctx context.Context, request dto.CreatePermissions) (entity.ApprovalRequest, error)
	CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error)
	Decide(ctx context.Context, request dto.Review) (entity.ApprovalRequest, error)
	Cancel(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error)
}

type Executor interface {
	Execute(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error)
}
