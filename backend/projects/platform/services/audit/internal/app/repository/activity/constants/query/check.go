package query

const ConflictIdentityLookupLimit = 2

const (
	CheckStorage = "SELECT project_id, subject_account_id, occurrence_id FROM audit.activities LIMIT 0"
)
