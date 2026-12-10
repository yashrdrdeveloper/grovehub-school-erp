package projectactivity

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type Service interface {
	Write(context.Context, string, dto.Input) error
	Search(context.Context, string, dto.SearchInput) (dto.SearchPage, error)
}
