package helpers

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	fields "grovehub/services/audit/internal/app/constants/search"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/validators/activity/constants"
)

func Normalize(input dto.Search) (coresearch.Query[string], error) {
	invalid := definitions.ErrInvalidSearch
	if utils.IsNotEmpty(input.Scope) && input.Scope != constants.ScopeMe {
		return coresearch.Query[string]{}, invalid
	}

	terms, err := coresearch.NormalizeSearchTerms(input.SearchText, constants.MaxSearchTextBytes, constants.MaxSearchTerms, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}

	page, rows, offset, err := coresearch.ResolvePage(input.PageInfo, invalid)
	if err != nil || offset > constants.MaxOffset {
		return coresearch.Query[string]{}, invalid
	}

	sortValidators := sortFields()
	sorts, err := coresearch.NormalizeSorts(input.Sort, coresearch.QuerySort{Field: fields.OccurredAt, Direction: coresearch.DirectionDescending}, sortValidators, constants.MaxSorts, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}

	filters, err := coresearch.NormalizeFilters(input.Filters, filterFields(), constants.MaxFilters, constants.MaxFilterValues, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}

	cursor, err := coresearch.NormalizeMultiCursor(input.PageInfo.Cursor, sorts, sortValidators, ValidateID, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	if err := coresearch.ValidatePageCursor(input.PageInfo, page, rows, invalid); err != nil {
		return coresearch.Query[string]{}, err
	}

	if input.PageInfo.PageNumber == 0 {
		page = 0
	}

	return coresearch.Query[string]{
		SearchTerms: terms, Filters: filters, Sort: sorts[0], SecondarySorts: sorts[1:],
		Cursor: cursor, Limit: rows, PageNumber: page, Offset: offset,
	}, nil
}
