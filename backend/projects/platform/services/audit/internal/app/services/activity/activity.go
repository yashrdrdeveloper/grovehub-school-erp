package activity

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/activity"
)


type Service interface {
	Search(ctx context.Context, query dto.Search) (dto.Page, error)
}
