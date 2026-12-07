package impl

import "time"

const (
	defaultClaimLease      = 30 * time.Second
	minimumRetryDelay      = 1
	maximumRetryDelay      = 64
	retryBackoffMultiplier = 2
	secondsPerRetryUnit    = time.Second
	leaseLostMessage       = "messaging delivery lease lost"

	lockStrengthUpdate          = "UPDATE"
	lockOptionSkipLocked        = "SKIP LOCKED"
	claimableEventsCondition    = "(status = ? AND next_attempt_at <= ?) OR (status = ? AND lease_until <= ?)"
	claimEventsOrder            = "created_at, scope_level, project_id, tenant_id, event_id"
	identityCondition           = "scope_level = ? AND project_id = ? AND tenant_id = ? AND event_id = ?"
	leaseOwnershipCondition     = "status = ? AND attempts = ? AND lease_until > ?"
	sentEventProjection         = "scope_level, project_id, tenant_id, event_id"
	sentEventOrder              = "published_at, scope_level, project_id, tenant_id, event_id"
	sentEventAgeCondition       = "status = ? AND published_at < ?"
	deleteSentIdentityCondition = "(scope_level, project_id, tenant_id, event_id) IN (?)"

	statusColumn                = "status"
	leaseUntilColumn            = "lease_until"
	attemptsColumn              = "attempts"
	nextAttemptAtColumn         = "next_attempt_at"
	publishedAtColumn           = "published_at"
	attemptsIncrementExpression = "attempts + 1"
)
