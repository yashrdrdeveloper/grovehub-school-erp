package project

import (
	"grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

func ToResponse(value entity.Project) project.Response {
	return project.Response{
		ProjectID: value.ProjectID,
		Code:      value.Code,
		Name:      value.Name,
		Status:    value.Status,
		Version:   value.Version,
		CreatedAt: value.CreatedAt,
		UpdatedAt: value.UpdatedAt,
	}
}
