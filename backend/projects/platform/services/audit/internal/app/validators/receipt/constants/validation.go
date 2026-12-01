package constants

import "grovehub/services/audit/internal/app/constants/pagination"

const (
	ForbiddenTextCharacters = "\x00\r\n\t"
	MaxResourceTypeBytes    = 128
	MaxResourceIDBytes      = 256
	MaxOperationBytes       = 128
	MaxPageNumber           = pagination.MaxPageNumber
	MaxRowSize              = pagination.MaxRowSize
)
