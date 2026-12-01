package impl

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	coresearch "grovehub/libs/core/search"
	"grovehub/services/identity/internal/app/entity"
	searchconfig "grovehub/services/identity/internal/app/repository/account/helpers/search"
)

// Search requires a tenant predicate before invoking the trusted search configuration.
func (repository *Repository) Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error) {
	if strings.TrimSpace(tenantID) == "" || strings.TrimSpace(tenantID) != tenantID {
		return coresearch.QueryResult[entity.Account]{}, errors.New("account search requires tenant scope")
	}
	if err := checkOwner(ctx, &tenantID); err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}

	projection := repository.projection(ctx).Where("a.tenant_id = ?", tenantID)
	db := repository.dbFor(ctx).Table("(?) AS a", projection)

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
	if err := countDB.Model(&entity.Account{}).Select("COUNT(*)").Limit(-1).Offset(-1).Count(&total).Error; err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result, err := coresearch.Execute[string, entity.Account](db, query, searchconfig.AccountConfig)
	if err != nil {
		return coresearch.QueryResult[entity.Account]{}, err
	}
	result.TotalRecords = &total
	return result, nil
}
