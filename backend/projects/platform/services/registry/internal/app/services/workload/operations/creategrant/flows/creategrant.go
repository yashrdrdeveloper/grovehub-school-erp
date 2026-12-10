package flows

import (
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

type CreateGrant struct {
	WorkloadID string
	Input      dto.GrantInput
	Grant      entity.WorkloadGrant
}
