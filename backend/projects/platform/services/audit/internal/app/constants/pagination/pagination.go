package pagination

const (
	MaxPageNumber     = 10000
	MaxRowSize        = 100
	MaxLookaheadSize  = MaxRowSize + 1
	MaxOffset         = (MaxPageNumber - 1) * MaxRowSize
)
