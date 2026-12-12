package tenantrbacprovisionreceipt

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=TenantRBACProvisionReceipt
type Repository interface {
	Create(ctx context.Context, receipt entity.TenantRBACProvisionReceipt) error
}

type Reader interface {
	ExistsByTenant(ctx context.Context, tenantID string) (bool, error)
	TenantIDs(ctx context.Context) ([]string, error)
}
