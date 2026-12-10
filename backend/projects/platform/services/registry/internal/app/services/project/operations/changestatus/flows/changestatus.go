package flows

import (
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

type ChangeStatus struct {
	ProjectID string
	Input     dto.StatusInput
	Result    entity.Project
}
