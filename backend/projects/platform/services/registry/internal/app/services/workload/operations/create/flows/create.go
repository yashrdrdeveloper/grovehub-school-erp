package flows

import (
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

type Create struct {
	Input dto.CreateInput
	Value entity.Workload
}
