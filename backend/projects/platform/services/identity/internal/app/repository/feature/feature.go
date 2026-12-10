package feature

import (
	"context"
	"errors"

	"grovehub/services/identity/internal/app/entity"
)

var ErrNotFound = errors.New("identity feature not found")

// @Repository entity=Feature
type Repository interface {
	Create(ctx context.Context, feature entity.Feature) (bool, error)
	GetByCode(ctx context.Context, code string) (entity.Feature, error)
	ActivateByCode(ctx context.Context, code string) error
}

type ProjectRepository interface {
	CreateForProject(ctx context.Context, feature entity.Feature) (bool, error)
	GetByCodeForProject(ctx context.Context, code, projectID string) (entity.Feature, error)
}

type ProjectLifecycleRepository interface {
	ActivateForProject(ctx context.Context, projectID, code string) (int, error)
	ActiveForProject(ctx context.Context, projectID, code string) (string, error)
}
