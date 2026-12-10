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
	queries "grovehub/services/identity/internal/app/repository/account/constants/query"
	searchconfig "grovehub/services/identity/internal/app/repository/account/helpers/search"
	searchhelpers "grovehub/services/identity/internal/app/repository/helpers/search"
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

	projection := repository.projection(ctx).Where(queries.SearchTenant, tenantID)
	db := repository.dbFor(ctx).Table(queries.SearchProjection, projection)

	return searchAccounts(db, query)
}

func searchAccounts(db *gorm.DB, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error) {
	if query.PageNumber > 0 {
		return coresearch.Execute[string, entity.Account](db, query, searchconfig.AccountConfig)
	}
	total, err := searchhelpers.CursorTotal(db, query, searchconfig.AccountConfig, queries.SearchCount, &entity.Account{})
	if err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result, err := coresearch.Execute[string, entity.Account](db, query, searchconfig.AccountConfig)
	if err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result.TotalRecords = &total
	return result, nil
}
