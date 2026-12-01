package impl

import (
	"context"
	"grovehub/libs/platform/scope"
	"grovehub/services/audit/internal/app/constants/pagination"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/receipt/helpers"
)

func (repository *Repository) Search(ctx context.Context, target scope.Target, input dto.SearchInput) ([]entity.MutationReceipt, error) {
	if target.Level != scope.Tenant || scope.ValidateTarget(target) != nil ||
		!pagination.Valid(input.PageNumber, input.RowSize) {
		return nil, scope.ErrDenied
	}
	query, args := helpers.SearchQuery(target, input)

	rows, err := repository.db.WithContext(ctx).Raw(query, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entity.MutationReceipt, 0, input.RowSize+1)
	for rows.Next() {
		value, err := helpers.Scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}
