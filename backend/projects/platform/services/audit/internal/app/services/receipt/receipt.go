package receipt

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/libs/platform/scope"
)

type Service interface {
	Write(context.Context, scope.Target, dto.Input) error
	Get(context.Context, scope.Target, string) (dto.Response, error)
	Search(context.Context, scope.Target, dto.SearchInput) (dto.SearchPage, error)
}
