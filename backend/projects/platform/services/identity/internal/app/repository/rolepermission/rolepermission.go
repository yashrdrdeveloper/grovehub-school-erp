package rolepermission

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=RolePermission
type Repository interface {
	Replace(ctx context.Context, tenantID, roleID string, grants []entity.RolePermission) error
}

type ProvisioningRepository interface {
	Create(ctx context.Context, grant entity.RolePermission) error
	Exists(ctx context.Context, tenantID, permissionID string) (bool, error)
}

type ReviewerEligibilityReader interface {
	CountEligibleReviewers(ctx context.Context, tenantID, permissionCode, featureCode string, roleID *string) (int64, error)
}
