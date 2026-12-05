package search

import (
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/identity/internal/app/constants/search"
)

// AccountConfig is the resource-owned allowlist of trusted SQL expressions.
// Untrusted JSON field names must never be interpolated as raw SQL.
var AccountConfig = coresearch.Config{
	SearchExpression: "a.search_details",
	CursorExpression: "a.account_id",
	ScalarFields: map[string]coresearch.ScalarField{
		searchfield.AccountID:     {Expression: "a.account_id::text"},
		searchfield.PersonGID:     {Expression: "a.person_gid::text"},
		searchfield.Username:      {Expression: "LOWER(COALESCE(a.username,''))"},
		searchfield.Email:         {Expression: "LOWER(a.email)"},
		searchfield.Status:        {Expression: "a.status"},
		searchfield.PrimaryRoleID: {Expression: "COALESCE(a.primary_role_id,'')"},
		searchfield.CreatedAt:     {Expression: "a.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt:     {Expression: "a.updated_at", Cast: "::timestamptz"},
	},
	SortFields: map[string]coresearch.SortField{
		searchfield.AccountID: {Expression: "a.account_id", Cast: "::uuid"},
		searchfield.Username:  {Expression: "LOWER(COALESCE(a.username,''))", Cast: "::text"},
		searchfield.Status:    {Expression: "a.status", Cast: "::text"},
		searchfield.CreatedAt: {Expression: "a.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt: {Expression: "a.updated_at", Cast: "::timestamptz"},
	},
}
