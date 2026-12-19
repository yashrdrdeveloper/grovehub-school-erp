// Package dto exposes Identity account wire contracts without the in-process client implementation.
package dto

import (
	"grovehub/libs/core/search"
	internal "grovehub/services/identity/internal/app/dto/account"
)

type (
	Create         = internal.Create
	CreateResult   = internal.CreateResult
	Account        = internal.Account
	Update         = internal.Update
	GetRequest     = internal.GetRequest
	ByID           = internal.ByID
	SearchRequest  = internal.SearchRequest
	SearchResult   = search.Result[internal.Account]
	CreateContract = internal.CreateRequest
)
