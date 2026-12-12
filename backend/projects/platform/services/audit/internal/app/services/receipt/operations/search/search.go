package search

import (
	"context"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type SearchOperation interface {
	Search(context.Context, scope.Target, dto.SearchInput) (dto.SearchPage, error)
}
