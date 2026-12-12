package search

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/activity"
)

type SearchOperation interface {
	Search(context.Context, dto.Search) (dto.Page, error)
}
