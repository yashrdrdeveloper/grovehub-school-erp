package approvalpolicystep

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ApprovalPolicyStep
type Repository interface {
	Create(ctx context.Context, step entity.ApprovalPolicyStep) error
	ListByPolicy(ctx context.Context, tenantID, policyID string) ([]entity.ApprovalPolicyStep, error)
}
