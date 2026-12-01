package activity

import (
	"context"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
)

var ErrForbidden = definitions.ErrForbidden
var ErrInvalidSearch = definitions.ErrInvalidSearch

type Service interface {
	Search(ctx context.Context, query dto.Search) (dto.Page, error)
}
