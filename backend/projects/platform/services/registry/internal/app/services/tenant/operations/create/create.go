package create

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
)

type CreateOperation interface {
	Create(ctx context.Context, projectID string, input dto.CreateInput) (entity.Tenant, error)
}
