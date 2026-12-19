// Package dto exposes Platform Mutation Receipt wire contracts.
package dto

import (
	"grovehub/libs/core/request"
	internal "grovehub/services/audit/internal/app/dto/receipt"
)

type (
	Input         = internal.Input
	Response      = internal.Response
	Params        = internal.Params
	GetParams     = internal.GetParams
	WriteRequest  = internal.WriteRequest
	GetRequest    = internal.GetRequest
	SearchInput   = internal.SearchInput
	SearchRequest = internal.SearchRequest
	SearchPage    = internal.SearchPage
	Empty         = request.Empty
)
