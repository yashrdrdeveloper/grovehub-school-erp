package impl

import (
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/activity"
	"grovehub/services/audit/internal/app/mappers/helpers"
)

type ActivityMapper struct{}

var _ activity.ActivityMapper = (*ActivityMapper)(nil)

func NewActivityMapper() activity.ActivityMapper {
	return &ActivityMapper{}
}

func (mapper *ActivityMapper) ToResponses(values []entity.Activity) []dto.ActivityResponse {
	return helpers.MapResponses(values, mapper.ToResponse)
}
