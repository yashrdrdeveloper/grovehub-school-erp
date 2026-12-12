package replay

import (
	"context"
	dto "grovehub/services/audit/internal/app/dto/replay"
)

type ReplayOperation interface {
	Replay(context.Context, dto.Request) (dto.Result, error)
}
