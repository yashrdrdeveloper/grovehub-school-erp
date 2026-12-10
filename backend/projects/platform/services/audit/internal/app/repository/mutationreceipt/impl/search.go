package impl

import (
	"context"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/helpers/pagination"
	repositoryhelpers "grovehub/services/audit/internal/app/repository/helpers"
	"grovehub/services/audit/internal/app/repository/mutationreceipt/helpers"
)

func (repository *Repository) Search(ctx context.Context, target scope.Target, input dto.SearchInput) ([]entity.MutationReceipt, error) {
	if target.Level != scope.Tenant || scope.ValidateTarget(target) != nil ||
		!pagination.IsValidPagination(input.PageNumber, input.RowSize) {
		return nil, scope.ErrDenied
	}
	query, args := helpers.SearchQuery(target, input)

	rows, err := repository.db.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		return nil, err
	}
	return repositoryhelpers.CollectRows(rows, pagination.Lookahead(input.RowSize), helpers.Scan)
}
