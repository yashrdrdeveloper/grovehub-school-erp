package flows

import (
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type Write struct {
	Target     scope.Target
	Request    dto.Input
	WorkloadID string
}
