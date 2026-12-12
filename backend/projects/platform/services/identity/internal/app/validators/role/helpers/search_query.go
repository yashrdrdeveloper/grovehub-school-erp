package helpers

import (
	"strings"

	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	validationlimits "grovehub/services/identity/internal/app/validators/constants"
)

// NormalizeSearch converts the typed search contract into a repository query.
func NormalizeSearch(request coresearch.Request) (coresearch.Query[string], error) {
	invalid := apperrors.ErrInvalidRoleSearch
	if strings.ContainsRune(request.SearchText, 0) {
		return coresearch.Query[string]{}, invalid
	}
	terms, err := coresearch.NormalizeSearchTerms(request.SearchText, validationlimits.MaxSearchTextLength, validationlimits.MaxSearchTerms, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	page, rows, offset, err := coresearch.ResolvePage(request.PageInfo, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	sorts := SortFields()
	ordered, err := coresearch.NormalizeSorts(request.Sort, coresearch.QuerySort{
		Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending,
	}, sorts, validationlimits.MaxSortFields, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	filters, err := coresearch.NormalizeFilters(request.Filters, FilterFields(), validationlimits.MaxFilters, validationlimits.MaxFilterValues, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	cursor, err := coresearch.NormalizeMultiCursor(request.PageInfo.Cursor, ordered, sorts, ValidateRoleCursor, invalid)
	if err != nil {
		return coresearch.Query[string]{}, err
	}
	if err := coresearch.ValidatePageCursor(request.PageInfo, page, rows, invalid); err != nil {
		return coresearch.Query[string]{}, err
	}
	if coreutils.IsEqual(request.PageInfo.PageNumber, 0) {
		page = 0
	}
	return coresearch.Query[string]{
		SearchTerms: terms, Filters: filters, Sort: ordered[0], SecondarySorts: ordered[1:],
		Cursor: cursor, Limit: rows, PageNumber: page, Offset: offset,
	}, nil
}
