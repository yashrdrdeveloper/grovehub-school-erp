package create

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	CreateLifecycle(ctx context.Context, request dto.CreateLifecycle) (entity.ApprovalRequest, error)
	CreatePermissions(ctx context.Context, request dto.CreatePermissions) (entity.ApprovalRequest, error)
	CreateAssignment(ctx context.Context, request dto.CreateAssignment) (entity.ApprovalRequest, error)
}
