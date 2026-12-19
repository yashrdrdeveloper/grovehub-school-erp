package tenant

import (
	"context"

	status "grovehub/services/registry/internal/app/constants/domain"
	"grovehub/services/registry/internal/app/entity"
)

// @Repository entity=Tenant
type TenantRepository interface {
	ListAll(ctx context.Context) ([]entity.Tenant, error)
	Find(ctx context.Context, projectID, tenantID string) (entity.Tenant, error)
	Create(ctx context.Context, value entity.Tenant) (entity.Tenant, error)
	ChangeStatus(ctx context.Context, projectID, tenantID string, expectedVersion int64, next status.Status) (entity.Tenant, error)
	InvalidateProjectSessions(ctx context.Context, projectID string) error
}
