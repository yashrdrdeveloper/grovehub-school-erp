package approvalpolicyreceipt

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ApprovalPolicyReceipt
type Repository interface {
	Create(ctx context.Context, receipt entity.ApprovalPolicyReceipt) error
}
