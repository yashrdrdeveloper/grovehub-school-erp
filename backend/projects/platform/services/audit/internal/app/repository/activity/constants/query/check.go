package query

const ConflictIdentityLookupLimit = 2

const (
	CheckStorage       = "SELECT project_id, subject_account_id, occurrence_id FROM audit.activities LIMIT 0"
	CheckEventReceipts = "SELECT project_id, tenant_id, source_event_id FROM audit.event_receipts LIMIT 0"
)
