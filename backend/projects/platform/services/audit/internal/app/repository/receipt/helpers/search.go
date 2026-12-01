package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/helpers/pagination"
	queries "grovehub/services/audit/internal/app/repository/receipt/constants/query"
)

// SearchQuery only appends allowlisted predicates; values remain bound parameters.
func SearchQuery(target scope.Target, input dto.SearchInput) (string, []any) {
	query := queries.Search
	args := []any{target.ProjectID, target.TenantID}
	if utils.IsNotEmpty(input.ResourceType) {
		query += queries.ResourceTypeFilter
		args = append(args, input.ResourceType)
	}
	if utils.IsNotEmpty(input.ResourceID) {
		query += queries.ResourceIDFilter
		args = append(args, input.ResourceID)
	}
	if utils.IsNotEmpty(input.Operation) {
		query += queries.OperationFilter
		args = append(args, input.Operation)
	}
	query += queries.SearchOrder
	args = append(args, pagination.Lookahead(input.RowSize), pagination.Offset(input.PageNumber, input.RowSize))
	return query, args
}
