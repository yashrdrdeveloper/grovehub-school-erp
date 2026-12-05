package role

import (
	"strings"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	validationlimits "grovehub/services/identity/internal/app/validators/constants"
	"grovehub/services/identity/internal/app/validators/role/helpers"
)

var ErrInvalidSearch = helpers.ErrInvalidSearch

func NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	if strings.ContainsRune(request.SearchText, 0) {
		return coresearch.Query[string]{}, ErrInvalidSearch
	}
	terms, err := coresearch.NormalizeSearchTerms(request.SearchText, validationlimits.MaxSearchTextLength, validationlimits.MaxSearchTerms, ErrInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	page, rows, offset, err := coresearch.ResolvePage(request.PageInfo, ErrInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	sorts := helpers.SortFields()
	ordered, err := coresearch.NormalizeSorts(request.Sort, coresearch.QuerySort{
		Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending,
	}, sorts, validationlimits.MaxSortFields, ErrInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	filters, err := coresearch.NormalizeFilters(request.Filters, helpers.FilterFields(), validationlimits.MaxFilters, validationlimits.MaxFilterValues, ErrInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	cursor, err := coresearch.NormalizeMultiCursor(request.PageInfo.Cursor, ordered, sorts, helpers.ValidateRoleCursor, ErrInvalidSearch)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	if err := coresearch.ValidatePageCursor(request.PageInfo, page, rows, ErrInvalidSearch); err != nil {
		return coresearch.Query[string]{}, err
	}
	if utils.IsEqual(request.PageInfo.PageNumber, 0) {
		page = 0
	}
	return coresearch.Query[string]{
		SearchTerms: terms, Filters: filters, Sort: ordered[0], SecondarySorts: ordered[1:],
		Cursor: cursor, Limit: rows, PageNumber: page, Offset: offset,
	}, nil
}
