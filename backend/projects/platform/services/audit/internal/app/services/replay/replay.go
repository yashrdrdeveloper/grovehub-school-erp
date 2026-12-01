package replay

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/replay"
)

type Service interface {
	Replay(ctx context.Context, input dto.Request) (dto.Result, error)
}
