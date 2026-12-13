package receipt

import (
	"grovehub/libs/core/request"
	internal "grovehub/services/audit/internal/app/client/receipt"
	implementation "grovehub/services/audit/internal/app/client/receipt/impl"
	dto "grovehub/services/audit/internal/app/dto/receipt"
)

type (
	Input         = dto.Input
	Response      = dto.Response
	Params        = dto.Params
	GetParams     = dto.GetParams
	WriteRequest  = dto.WriteRequest
	GetRequest    = dto.GetRequest
	SearchInput   = dto.SearchInput
	SearchRequest = dto.SearchRequest
	SearchPage    = dto.SearchPage
	Empty         = request.Empty
)

// Client dispatches tenant receipt requests through authenticated HTTP routes.
type Client = internal.Client

var New = implementation.NewReceiptClient
