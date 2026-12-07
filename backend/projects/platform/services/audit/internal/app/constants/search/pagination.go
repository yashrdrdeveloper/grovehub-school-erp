package search

const (
	MinPageNumber    = 1
	MinRowSize       = 1
	MinResultLimit   = 1
	MinOffset        = 0
	MaxPageNumber    = 10000
	MaxRowSize       = 100
	MaxLookaheadSize = MaxRowSize + 1
	MaxOffset        = (MaxPageNumber - 1) * MaxRowSize
)
