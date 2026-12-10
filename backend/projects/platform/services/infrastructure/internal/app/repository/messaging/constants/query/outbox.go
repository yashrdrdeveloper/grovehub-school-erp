package query

const (
	ReplaySentEventProjection = "event_id, topic, payload, metadata"
	ReplaySentEventCondition  = "event_id = ? AND status = ? AND scope_level = 'TENANT' AND project_id = ? AND tenant_id = ?"

	LockStrengthUpdate          = "UPDATE"
	LockOptionSkipLocked        = "SKIP LOCKED"
	ClaimableEventsCondition    = "(status = ? AND next_attempt_at <= ?) OR (status = ? AND lease_until <= ?)"
	ClaimEventsOrder            = "created_at, scope_level, project_id, tenant_id, event_id"
	IdentityCondition           = "scope_level = ? AND project_id = ? AND tenant_id = ? AND event_id = ?"
	LeaseOwnershipCondition     = "status = ? AND attempts = ? AND lease_until > ?"
	SentEventProjection         = "scope_level, project_id, tenant_id, event_id"
	SentEventOrder              = "published_at, scope_level, project_id, tenant_id, event_id"
	SentEventAgeCondition       = "status = ? AND published_at < ?"
	DeleteSentIdentityCondition = "(scope_level, project_id, tenant_id, event_id) IN (?)"

	StatusColumn                = "status"
	LeaseUntilColumn            = "lease_until"
	AttemptsColumn              = "attempts"
	NextAttemptAtColumn         = "next_attempt_at"
	PublishedAtColumn           = "published_at"
	AttemptsIncrementExpression = "attempts + 1"
)
