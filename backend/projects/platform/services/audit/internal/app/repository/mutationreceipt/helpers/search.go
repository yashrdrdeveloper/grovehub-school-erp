package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/helpers/pagination"
	queries "grovehub/services/audit/internal/app/repository/mutationreceipt/constants/query"
)

// SearchQuery only appends allowlisted predicates; values remain bound parameters.
func SearchQuery(target scope.Target, input dto.SearchInput) (string, []any) {
	query := queries.Search
	args := []any{target.ProjectID, target.TenantID}
	filters := []struct {
		predicate string
		value     string
	}{
		{predicate: queries.ResourceTypeFilter, value: input.ResourceType},
		{predicate: queries.ResourceIDFilter, value: input.ResourceID},
		{predicate: queries.OperationFilter, value: input.Operation},
	}

	for _, filter := range filters {
		if utils.IsEmpty(filter.value) {
			continue
		}

		query += filter.predicate
		args = append(args, filter.value)
	}

	query += queries.SearchOrder
	args = append(args, pagination.Lookahead(input.RowSize), pagination.Offset(input.PageNumber, input.RowSize))
	return query, args
}
