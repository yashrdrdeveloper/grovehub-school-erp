package flows

import (
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/entity"
)

type Replay struct {
	Request dto.Request
	Entry   entity.Activity
	Result  dto.Result
}
