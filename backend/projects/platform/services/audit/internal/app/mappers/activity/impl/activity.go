package impl

import (
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/activity"
)

type ActivityMapper struct{}

var _ activity.ActivityMapper = (*ActivityMapper)(nil)

func NewActivityMapper() activity.ActivityMapper {
	return &ActivityMapper{}
}

func (mapper *ActivityMapper) ToResponses(values []entity.Activity) []dto.ActivityResponse {
	if values == nil {
		return nil
	}

	result := make([]dto.ActivityResponse, 0, len(values))
	for _, value := range values {
		result = append(result, mapper.ToResponse(value))
	}
	return result
}
