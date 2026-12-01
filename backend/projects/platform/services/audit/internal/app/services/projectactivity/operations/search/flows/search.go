package flows

import (
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
)

type Search struct {
	ProjectID string
	Request   dto.SearchInput
	Rows      []entity.ProjectActivity
}
