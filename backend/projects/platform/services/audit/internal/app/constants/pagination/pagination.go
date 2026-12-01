package pagination

const (
	MaxPageNumber     = 10000
	MaxRowSize        = 100
	MaxLookaheadSize  = MaxRowSize + 1
	MaxOffset         = (MaxPageNumber - 1) * MaxRowSize
)

func Valid(pageNumber, rowSize int) bool {
	return pageNumber >= 1 && pageNumber <= MaxPageNumber &&
		rowSize >= 1 && rowSize <= MaxRowSize
}
