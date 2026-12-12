package search

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type SearchOperation interface {
	Search(context.Context, string, dto.SearchInput) (dto.SearchPage, error)
}
