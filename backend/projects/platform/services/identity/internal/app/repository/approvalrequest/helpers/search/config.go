package search

import (
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/identity/internal/app/constants/search"
)

var Config = coresearch.Config{
	SearchExpression: "concat_ws(' ', r.request_id::text, r.request_type, r.status)",
	CursorExpression: "r.request_id",
	ScalarFields: map[string]coresearch.ScalarField{
		searchfield.RequestID:   {Expression: "r.request_id::text"},
		searchfield.RequestType: {Expression: "r.request_type"},
		searchfield.Status:      {Expression: "r.status"},
		searchfield.CreatedAt:   {Expression: "r.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt:   {Expression: "r.updated_at", Cast: "::timestamptz"},
		searchfield.ExpiresAt:   {Expression: "r.expires_at", Cast: "::timestamptz"},
	},
	SortFields: map[string]coresearch.SortField{
		searchfield.RequestID:   {Expression: "r.request_id", Cast: "::uuid"},
		searchfield.RequestType: {Expression: "r.request_type", Cast: "::text"},
		searchfield.Status:      {Expression: "r.status", Cast: "::text"},
		searchfield.CreatedAt:   {Expression: "r.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt:   {Expression: "r.updated_at", Cast: "::timestamptz"},
		searchfield.ExpiresAt:   {Expression: "r.expires_at", Cast: "::timestamptz"},
	},
}
