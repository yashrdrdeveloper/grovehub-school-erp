package projectactivity

import (
	"context"
	"errors"

	"grovehub/services/audit/internal/app/entity"
)

var ErrConflict = errors.New("project activity occurrence conflict")

// @Repository entity=ProjectActivity
type Repository interface {
	Insert(context.Context, entity.ProjectActivity) error
	Search(context.Context, string, int, int) ([]entity.ProjectActivity, error)
}

// Storage adds startup checks without expanding the business repository contract.
type Storage interface {
	Repository
	Check(ctx context.Context) error
}
