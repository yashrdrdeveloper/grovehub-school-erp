package activity

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/audit/internal/app/dto/activity"
)

type ActivityValidator interface {
	SearchRules() coreannotation.ValidationRules[dto.SearchRequest]
	Normalize(dto.Search) (coresearch.Query[string], error)
}
