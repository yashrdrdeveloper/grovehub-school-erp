package replay

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/replay"
)

type ReplayValidator interface {
	ReplayRules() coreannotation.ValidationRules[dto.Request]
}
