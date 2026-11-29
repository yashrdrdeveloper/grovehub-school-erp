package operator

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/operator"
	"grovehub/services/audit/internal/app/dto/producer"
)

type Service interface {
	Store(context.Context, producer.OperatorActivity) error
	Search(context.Context, dto.SearchInput) (dto.SearchPage, error)
}
