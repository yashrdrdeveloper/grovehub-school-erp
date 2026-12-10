package flows

import (
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	"time"
)

type RegisterKey struct {
	WorkloadID string
	Input      dto.KeyInput
	Key        entity.WorkloadKey
	CreatedAt  time.Time
}
