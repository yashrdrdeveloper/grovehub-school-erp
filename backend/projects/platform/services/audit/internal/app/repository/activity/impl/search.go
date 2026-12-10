package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	queries "grovehub/services/audit/internal/app/repository/activity/constants/query"
	activitysearch "grovehub/services/audit/internal/app/repository/activity/helpers/search"
)

// Tenant and self-visibility predicates must precede shared search.
func (repository *Repository) Search(ctx context.Context, projectID string, tenantID string, selfAccountID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Activity], error) {
	if utils.IsInvalidUUID(projectID) || utils.IsEmpty(tenantID) {
		return coresearch.QueryResult[entity.Activity]{}, coresearch.ErrInvalidQuery
	}
	db := repository.db.WithContext(ctx).Table(queries.ActivitySearchTable).Where(queries.TenantScope, projectID, tenantID)
	if utils.IsNotEmpty(selfAccountID) {
		db = db.Where(queries.SelfScope, selfAccountID)
	}
	return coresearch.Execute[string, entity.Activity](db, query, activitysearch.SearchConfig)
}
