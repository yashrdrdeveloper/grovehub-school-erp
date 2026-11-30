package flows

import (
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
)

type Search struct {
	Request       dto.Search
	ProjectID     string
	TenantID      string
	SelfAccountID string
	Query         coresearch.Query[string]
	Rows          coresearch.QueryResult[entity.Activity]
}
