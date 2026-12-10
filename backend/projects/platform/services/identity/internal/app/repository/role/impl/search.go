package impl

import (
	"context"
	"encoding/json"
	"strings"

	coredatabase "grovehub/libs/core/database"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	searchhelpers "grovehub/services/identity/internal/app/repository/helpers/search"
	"grovehub/services/identity/internal/app/repository/role"
	queries "grovehub/services/identity/internal/app/repository/role/constants/query"
	searchconfig "grovehub/services/identity/internal/app/repository/role/helpers/search"
)

func (repository *Repository) Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[role.Detail], error) {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return coresearch.QueryResult[role.Detail]{}, role.ErrScopeRequired
	}
	if !repository.available(ctx) {
		return coresearch.QueryResult[role.Detail]{}, coredatabase.ErrMissingDatabase
	}
	db := coredatabase.TransactionDB(ctx, repository.db).Table(queries.SearchTable).Where(queries.SearchTenant, tenantID)
	// Legacy cursor requests also receive the filtered total, as Account Search does.
	var legacyTotal *int64
	if query.PageNumber == 0 {
		count, err := searchhelpers.CursorTotal(db, query, searchconfig.RoleConfig, queries.SearchCount, nil)
		if err != nil {
			return coresearch.QueryResult[role.Detail]{}, err
		}
		legacyTotal = &count
	}
	rows, err := coresearch.Execute[string, detailRow](db.Select(queries.DetailProjection), query, searchconfig.RoleConfig)
	if err != nil {
		return coresearch.QueryResult[role.Detail]{}, err
	}
	if utils.IsNotNull(legacyTotal) {
		rows.TotalRecords = legacyTotal
	}
	result := coresearch.QueryResult[role.Detail]{Items: make([]role.Detail, 0, len(rows.Items)), HasNext: rows.HasNext, TotalRecords: rows.TotalRecords}
	for _, row := range rows.Items {
		detail := role.Detail{Role: row.Role}
		if err := json.Unmarshal([]byte(row.PersonaJSON), &detail.Personas); err != nil {
			return coresearch.QueryResult[role.Detail]{}, err
		}
		result.Items = append(result.Items, detail)
	}
	return result, nil
}
