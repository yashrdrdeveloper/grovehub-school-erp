package query

const (
	CastText      = "::text"
	CastUUID      = "::uuid"
	CastTimestamp = "::timestamptz"

	AuditIDColumn          = "a.audit_id"
	AssetIDColumn          = "a.asset_id"
	ActorIDColumn          = "a.actor_id"
	PersonIDColumn         = "a.person_id"
	SubjectAccountIDColumn = "a.subject_account_id"
	OccurrenceIDColumn     = "a.occurrence_id"
	AssetTypeColumn        = "a.asset_type"
	AuditTypeColumn        = "a.audit_type"
	OperationColumn        = "a.operation"
	SourceColumn           = "a.source"
	OccurredAtColumn       = "a.occurred_at"
	IngestedAtColumn       = "a.ingested_at"

	SearchExpression = "(a.asset_type || ' ' || a.asset_id::text || ' ' || a.audit_type || ' ' || a.operation || ' ' || a.source || ' ' || a.audit_id::text)"
)
