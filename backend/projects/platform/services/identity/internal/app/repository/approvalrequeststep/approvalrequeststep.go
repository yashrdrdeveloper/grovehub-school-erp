package approvalrequeststep

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ApprovalRequestStep
type Repository interface {
	Insert(ctx context.Context, step entity.ApprovalRequestStep) error
}
