package config

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/services/audit/internal/app/constants/data/fields"
)

// Search metadata only: never search raw payload, digest or tenant identifier.
var SearchConfig = coresearch.Config{
	SearchExpression: "(a.asset_type || ' ' || a.asset_id::text || ' ' || a.audit_type || ' ' || a.operation || ' ' || a.source || ' ' || a.audit_id::text)",
	CursorExpression: "a.audit_id",
	ScalarFields: map[string]coresearch.ScalarField{
		fields.AuditID: {Expression: "a.audit_id::text"},
		fields.AssetID: {Expression: "a.asset_id::text"},
		fields.ActorID: {Expression: "a.actor_id::text"},
		fields.PersonID: {Expression: "a.person_id::text"},
		fields.SubjectAccountID: {Expression: "a.subject_account_id::text"},
		fields.OccurrenceID: {Expression: "a.occurrence_id::text"},
		fields.AssetType: {Expression: "a.asset_type"},
		fields.AuditType: {Expression: "a.audit_type"},
		fields.Operation: {Expression: "a.operation"},
		fields.Source: {Expression: "a.source"},
		fields.OccurredAt: {Expression: "a.occurred_at", Cast: "::timestamptz"},
		fields.IngestedAt: {Expression: "a.ingested_at", Cast: "::timestamptz"},
	},
	SortFields: map[string]coresearch.SortField{
		fields.AuditID: {Expression: "a.audit_id", Cast: "::uuid"},
		fields.OccurredAt: {Expression: "a.occurred_at", Cast: "::timestamptz"},
		fields.IngestedAt: {Expression: "a.ingested_at", Cast: "::timestamptz"},
		fields.AssetType: {Expression: "a.asset_type", Cast: "::text"},
		fields.AuditType: {Expression: "a.audit_type", Cast: "::text"},
		fields.Operation: {Expression: "a.operation", Cast: "::text"},
		fields.Source: {Expression: "a.source", Cast: "::text"},
	},
}
