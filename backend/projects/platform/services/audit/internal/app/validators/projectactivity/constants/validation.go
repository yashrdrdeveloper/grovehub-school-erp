package constants

import (
	"time"

	pagination "grovehub/services/audit/internal/app/constants/search"
)

const (
	OperationPattern = "^[A-Z][A-Z0-9_.-]{0,127}$"
	MaxFutureSkew    = 5 * time.Minute
	MaxPageNumber    = pagination.MaxPageNumber
	MaxRowSize       = pagination.MaxRowSize
)
