package constants

import "time"

const (
	OperationPattern = "^[A-Z][A-Z0-9_.-]{0,127}$"
	MaxFutureSkew    = 5 * time.Minute
	MaxPageNumber    = 10000
	MaxRowSize       = 100
)
