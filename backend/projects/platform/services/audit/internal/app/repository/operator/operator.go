package operator

import (
	"context"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/operator/constants"
)

var ErrConflict = constants.ErrConflict

type Repository interface {
	InsertActivity(context.Context, entity.OperatorActivity) error
	SearchActivities(context.Context, int, int) ([]entity.OperatorActivity, error)
}
