package pagination

import "grovehub/services/audit/internal/app/constants/pagination"

func IsValidPagination(pageNumber, rowSize int) bool {
	return pageNumber >= 1 && pageNumber <= pagination.MaxPageNumber &&
		rowSize >= 1 && rowSize <= pagination.MaxRowSize
}
