package projectactivity

import (
	"grovehub/libs/core/request"
	internal "grovehub/services/audit/internal/app/client/projectactivity"
	implementation "grovehub/services/audit/internal/app/client/projectactivity/impl"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
)

type (
	Input         = dto.Input
	Response      = dto.Response
	Params        = dto.Params
	SearchInput   = dto.SearchInput
	SearchPage    = dto.SearchPage
	WriteRequest  = dto.WriteRequest
	SearchRequest = dto.SearchRequest
	Empty         = request.Empty
)

// Client dispatches project activity requests through authenticated HTTP routes.
type Client = internal.Client

var New = implementation.NewProjectActivityClient
