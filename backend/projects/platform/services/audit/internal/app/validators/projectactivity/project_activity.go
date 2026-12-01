package projectactivity

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type ProjectActivityValidator interface {
	WriteRules() coreannotation.ValidationRules[dto.Input]
	SearchRules() coreannotation.ValidationRules[dto.SearchInput]
}
