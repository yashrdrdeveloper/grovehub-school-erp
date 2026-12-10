package projectpermissionprovisionreceipt

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=ProjectPermissionProvisionReceipt
type Repository interface {
	Create(ctx context.Context, receipt entity.ProjectPermissionProvisionReceipt) (bool, error)
}
