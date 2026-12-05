package pagination

import pagination "grovehub/services/audit/internal/app/constants/search"

func IsValidPagination(pageNumber, rowSize int) bool {
	return pageNumber >= 1 && pageNumber <= pagination.MaxPageNumber &&
		rowSize >= 1 && rowSize <= pagination.MaxRowSize
}

// Lookahead includes one extra record to determine whether another page exists.
func Lookahead(rowSize int) int {
	return rowSize + 1
}

func Offset(pageNumber, rowSize int) int {
	return (pageNumber - 1) * rowSize
}

func IsValidWindow(limit, offset int) bool {
	return limit >= 1 && limit <= pagination.MaxLookaheadSize &&
		offset >= 0 && offset <= pagination.MaxOffset
}

// TrimLookahead retains the requested page and reports whether more rows exist.
// Callers must validate every returned row before trimming.
func TrimLookahead[T any](values []T, rowSize int) ([]T, bool) {
	if len(values) > rowSize {
		return values[:rowSize], true
	}

	return values, false
}
