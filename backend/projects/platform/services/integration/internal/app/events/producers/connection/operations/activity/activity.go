package activity

import (
	"context"
	"time"

	"grovehub/services/integration/internal/app/entity"
)

type Operation interface {
	Record(context.Context, entity.Connection, string, time.Time) error
}
