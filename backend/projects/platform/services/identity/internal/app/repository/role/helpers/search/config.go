package search

import (
	coresearch "grovehub/libs/core/search"
	searchfield "grovehub/services/identity/internal/app/constants/search"
)

var RoleConfig = coresearch.Config{
	SearchExpression: "r.search_details",
	CursorExpression: "r.role_id",
	ScalarFields: map[string]coresearch.ScalarField{
		searchfield.RoleID:    {Expression: "r.role_id::text"},
		searchfield.Name:      {Expression: "r.normalized_name"},
		searchfield.Status:    {Expression: "r.status"},
		searchfield.CreatedAt: {Expression: "r.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt: {Expression: "r.updated_at", Cast: "::timestamptz"},
	},
	RelationFields: map[string]coresearch.RelationField{
		searchfield.Personas: {
			Table: "identity.role_personas", Alias: "rp",
			ParentCondition: "rp.tenant_id = r.tenant_id AND rp.role_id = r.role_id",
			ValueExpression: "rp.persona_code",
		},
	},
	SortFields: map[string]coresearch.SortField{
		searchfield.RoleID:    {Expression: "r.role_id", Cast: "::uuid"},
		searchfield.Name:      {Expression: "r.normalized_name", Cast: "::text"},
		searchfield.Status:    {Expression: "r.status", Cast: "::text"},
		searchfield.CreatedAt: {Expression: "r.created_at", Cast: "::timestamptz"},
		searchfield.UpdatedAt: {Expression: "r.updated_at", Cast: "::timestamptz"},
	},
}
