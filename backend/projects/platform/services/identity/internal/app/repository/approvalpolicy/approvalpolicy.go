package approvalpolicy

import (
	"context"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ApprovalPolicy
type Repository interface {
	CurrentVersion(ctx context.Context, tenantID string, requestType kind.RequestType) (int64, error)
	Deactivate(ctx context.Context, tenantID string, requestType kind.RequestType) error
	Create(ctx context.Context, policy entity.ApprovalPolicy) error
}
