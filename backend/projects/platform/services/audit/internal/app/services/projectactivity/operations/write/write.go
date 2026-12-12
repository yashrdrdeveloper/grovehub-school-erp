package write

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type WriteOperation interface {
	Write(context.Context, string, dto.Input) error
}
