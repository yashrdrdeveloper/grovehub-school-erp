package approvaldecision

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ApprovalDecision
type Repository interface {
	Insert(ctx context.Context, decision entity.ApprovalDecision) error
}
