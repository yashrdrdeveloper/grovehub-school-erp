package replay

import (
	"context"

	dto "grovehub/services/audit/internal/app/dto/replay"
)

type Request = dto.Request
type Result = dto.Result

type Service interface {
	Replay(ctx context.Context, input Request) (Result, error)
}
