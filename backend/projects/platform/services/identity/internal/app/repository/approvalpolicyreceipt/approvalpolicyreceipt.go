package approvalpolicyreceipt

import (
	"context"
	"errors"
	"grovehub/services/identity/internal/app/entity"
)

var ErrNotFound = errors.New("identity approval policy receipt not found")

// @Repository entity=ApprovalPolicyReceipt
type Repository interface {
	Create(ctx context.Context, receipt entity.ApprovalPolicyReceipt) error
	LatestByTenant(ctx context.Context, tenantID string) (entity.ApprovalPolicyReceipt, error)
}
