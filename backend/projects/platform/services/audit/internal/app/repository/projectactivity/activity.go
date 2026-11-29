package projectactivity

import (
	"context"
	"errors"

	"grovehub/services/audit/internal/app/entity"
)

var ErrConflict = errors.New("project activity occurrence conflict")

type Repository interface {
	Insert(context.Context, entity.ProjectActivity) error
	Search(context.Context, string, int, int) ([]entity.ProjectActivity, error)
}
