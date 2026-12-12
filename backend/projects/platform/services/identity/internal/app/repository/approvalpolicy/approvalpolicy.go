package approvalpolicy

import (
	"context"
	"errors"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
)

var ErrNotFound = errors.New("identity approval policy not found")

// @Repository entity=ApprovalPolicy
type Repository interface {
	CurrentVersion(ctx context.Context, tenantID string, requestType kind.RequestType) (int64, error)
	FindActive(ctx context.Context, tenantID string, requestType kind.RequestType) (entity.ApprovalPolicy, error)
	Deactivate(ctx context.Context, tenantID string, requestType kind.RequestType) error
	Create(ctx context.Context, policy entity.ApprovalPolicy) error
}
