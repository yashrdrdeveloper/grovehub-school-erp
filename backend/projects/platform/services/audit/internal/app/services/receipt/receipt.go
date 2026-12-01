package receipt

import (
	"context"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type Service interface {
	Write(context.Context, scope.Target, dto.Input) error
	Get(context.Context, scope.Target, string) (dto.Response, error)
	Search(context.Context, scope.Target, dto.SearchInput) (dto.SearchPage, error)
}
