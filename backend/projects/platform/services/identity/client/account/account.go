package account

import (
	internal "grovehub/services/identity/internal/app/client/account"
	implementation "grovehub/services/identity/internal/app/client/account/impl"
	dto "grovehub/services/identity/internal/app/dto/account"
)

// Client-facing aliases expose the Identity-owned account DTOs.
type (
	Create        = dto.Create
	CreateResult  = dto.CreateResult
	Account       = dto.Account
	Update        = dto.Update
	GetRequest    = dto.GetRequest
	ByID          = dto.ByID
	SearchRequest = dto.SearchRequest
)

type Client = internal.Client

var New = implementation.NewAccountClient
