// Package dto exposes Platform Project Activity wire contracts.
package dto

import (
	"grovehub/libs/core/request"
	internal "grovehub/services/audit/internal/app/dto/projectactivity"
)

type (
	Input         = internal.Input
	Response      = internal.Response
	Params        = internal.Params
	SearchInput   = internal.SearchInput
	SearchPage    = internal.SearchPage
	WriteRequest  = internal.WriteRequest
	SearchRequest = internal.SearchRequest
	Empty         = request.Empty
)
