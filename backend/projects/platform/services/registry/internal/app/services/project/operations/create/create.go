package create

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

type CreateOperation interface {
	Create(ctx context.Context, input dto.CreateInput) (entity.Project, error)
}
