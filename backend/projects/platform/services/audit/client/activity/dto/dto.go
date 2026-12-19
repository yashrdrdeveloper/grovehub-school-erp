// Package dto exposes the Audit Activity request and response contracts.
package dto

import internal "grovehub/services/audit/internal/app/dto/activity"

type (
	SearchRequest    = internal.SearchRequest
	Search           = internal.Search
	ActivityResponse = internal.ActivityResponse
	Page             = internal.Page
)
