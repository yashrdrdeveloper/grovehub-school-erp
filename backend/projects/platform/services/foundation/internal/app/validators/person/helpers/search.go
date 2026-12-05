package helpers

import (
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/foundation/internal/app/constants/search"
	validationconstants "grovehub/services/foundation/internal/app/validators/person/constants"
)

// NormalizePersonSearchRequest assembles generic search rules with Person policy.
func NormalizePersonSearchRequest(request coresearch.Request) (coresearch.Query[string], coresearch.CursorPayload, error) {
	terms, err := coresearch.NormalizeSearchTerms(request.SearchText, validationconstants.MaxSearchTextLength, validationconstants.MaxSearchTerms, invalidPersonSearch())
	if err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}

	page, rows, offset, err := coresearch.ResolvePage(request.PageInfo, invalidPersonSearch())
	if err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}

	fallback := coresearch.QuerySort{Field: searchfield.CreatedAt, Direction: coresearch.DirectionDescending}
	sort, err := coresearch.NormalizeSort(request.Sort, fallback, personSortFields, invalidPersonSearch())
	if err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}

	filters, err := coresearch.NormalizeFilters(request.Filters, personSearchFields, validationconstants.MaxSearchFilters, validationconstants.MaxFilterValues, invalidPersonSearch())
	if err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}

	cursor, payload, err := coresearch.NormalizeCursor(request.PageInfo.Cursor, sort, personSortFields[sort.Field], coresearch.ValidateUUIDv7Cursor, invalidPersonSearchCursor())
	if err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}

	if err := coresearch.ValidatePageCursor(request.PageInfo, page, rows, invalidPersonSearchCursor()); err != nil {
		return coresearch.Query[string]{}, coresearch.CursorPayload{}, err
	}
	if request.PageInfo.PageNumber == 0 {
		page = 0
	}
	return coresearch.Query[string]{
		SearchTerms: terms,
		Filters:     filters,
		Sort:        sort,
		Cursor:      cursor,
		Limit:       rows,
		PageNumber:  page,
		Offset:      offset,
	}, payload, nil
}
