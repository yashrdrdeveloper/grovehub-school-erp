package permission

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/entity"
)

var ErrNotFound = errors.New("identity permission not found")

// @Repository entity=Permission
type Repository interface {
	Create(ctx context.Context, permission entity.Permission) (bool, error)
	GetByCode(ctx context.Context, code string) (entity.Permission, error)
	ActivateByCode(ctx context.Context, code string) error
}

type ProjectRepository interface {
	CreateForProject(ctx context.Context, permission entity.Permission) (bool, error)
	GetByCodeForProject(ctx context.Context, code, projectID string) (entity.Permission, error)
}

type ProjectLifecycleRepository interface {
	ActivateForProject(ctx context.Context, projectID, code string) (int, error)
	ActiveForProject(ctx context.Context, projectID, code string) (string, error)
}

type TenantPermission struct {
	ID          string
	Module      string
	FeatureCode string
	ProjectID   string
}

type CatalogEntry struct {
	Name      string
	ProjectID string
	Code      authconstants.PermissionCode
	Feature   authconstants.FeatureCode
}

// TenantCatalogReader resolves an active permission definition under the
// tenant's Registry ownership and entitlement boundaries.
type TenantCatalogReader interface {
	FindActiveForTenant(ctx context.Context, code, tenantID, projectID string) (TenantPermission, error)
}

type TenantCatalogLister interface {
	AvailableForTenant(ctx context.Context, tenantID, projectID string) ([]CatalogEntry, error)
}
