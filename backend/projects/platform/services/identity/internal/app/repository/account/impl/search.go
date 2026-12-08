package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/account/constants"
	searchconfig "grovehub/services/identity/internal/app/repository/account/helpers/search"
	queryconstants "grovehub/services/identity/internal/app/repository/constants/query"
)

// Search requires a tenant predicate before invoking the trusted search configuration.
func (repository *Repository) Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error) {
	if !repository.available(ctx) {
		return coresearch.QueryResult[entity.Account]{}, coredatabase.ErrMissingDatabase
	}

	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return coresearch.QueryResult[entity.Account]{}, errors.New(errorconstants.AccountSearchRequiresTenantScopeMessage)
	}
	if err := checkOwner(ctx, &tenantID); err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}

	projection := repository.projection(ctx).Where(constants.SearchTenant, tenantID)
	db := repository.dbFor(ctx).Table(constants.SearchProjection, projection)

	return searchAccounts(db, query)
}

func searchAccounts(db *gorm.DB, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error) {
	if query.PageNumber > 0 {
		return coresearch.Execute[string, entity.Account](db, query, searchconfig.AccountConfig)
	}
	// Legacy cursor-only requests still receive the filtered record count.
	countQuery := query
	countQuery.Cursor = nil
	countQuery.Offset = 0
	countDB, err := coresearch.Apply(db.Session(&gorm.Session{}), countQuery, searchconfig.AccountConfig)
	if err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	var total int64
	if err := countDB.Model(&entity.Account{}).Select(constants.SearchCount).Limit(queryconstants.GORMUnpaginatedValue).Offset(queryconstants.GORMUnpaginatedValue).Count(&total).Error; err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result, err := coresearch.Execute[string, entity.Account](db, query, searchconfig.AccountConfig)
	if err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result.TotalRecords = &total
	return result, nil
}
