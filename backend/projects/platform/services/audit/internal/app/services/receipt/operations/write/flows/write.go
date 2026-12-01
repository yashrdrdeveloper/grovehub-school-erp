package flows

import (
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/libs/platform/scope"
)

type Write struct {
	Target scope.Target
	Request dto.Input
	WorkloadID string
}
