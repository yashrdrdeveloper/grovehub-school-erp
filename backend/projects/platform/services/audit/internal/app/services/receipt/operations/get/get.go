package get

import (
	"context"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type GetOperation interface {
	Get(context.Context, scope.Target, string) (dto.Response, error)
}
