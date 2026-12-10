package flows

import (
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

type Create struct {
	Input dto.CreateInput
	Value entity.Project
}
