package flows

import (
	dto "grovehub/services/registry/internal/app/dto/capability"
	"grovehub/services/registry/internal/app/repository/capability"
)

type Register struct {
	Input      dto.RegisterInput
	WorkloadID string
	Values     []capability.Registration
}
