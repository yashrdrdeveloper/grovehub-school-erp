package flows

import (
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

type ChangeStatus struct {
	WorkloadID string
	Input      dto.StatusInput
	Result     entity.Workload
}
