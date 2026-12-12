package write

import (
	"context"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type WriteOperation interface {
	Write(context.Context, scope.Target, dto.Input) error
}
