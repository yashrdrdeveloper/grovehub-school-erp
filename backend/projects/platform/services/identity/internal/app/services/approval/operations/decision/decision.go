package decision

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
)

type Operation interface {
	Decide(ctx context.Context, request dto.Review) (entity.ApprovalRequest, error)
}
