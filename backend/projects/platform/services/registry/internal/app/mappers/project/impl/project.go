package impl

import "grovehub/services/registry/internal/app/mappers/project"

type ProjectMapper struct{}

var _ project.Mapper = (*ProjectMapper)(nil)

func NewProjectMapper() project.Mapper {
	return &ProjectMapper{}
}
