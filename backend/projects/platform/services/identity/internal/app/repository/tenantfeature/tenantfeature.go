package tenantfeature

import (
	"context"
	"grovehub/services/identity/internal/app/entity"
)

// @Repository entity=TenantFeature
type Repository interface {
	Set(ctx context.Context, value entity.TenantFeature) error
}

type ChangeRepository interface {
	SetIfChanged(ctx context.Context, value entity.TenantFeature) (bool, error)
}

type Reader interface {
	IsEnabled(ctx context.Context, tenantID string, featureCode string) (bool, error)
}
