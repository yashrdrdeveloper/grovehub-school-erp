package flows

import (
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type Write struct {
	ProjectID  string
	Request    dto.Input
	WorkloadID string
}
