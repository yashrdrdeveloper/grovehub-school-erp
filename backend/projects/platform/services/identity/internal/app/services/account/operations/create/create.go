package create

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/account"
)

type Operation interface {
	Create(context.Context, dto.Create, string) (dto.CreateResult, error)
}
