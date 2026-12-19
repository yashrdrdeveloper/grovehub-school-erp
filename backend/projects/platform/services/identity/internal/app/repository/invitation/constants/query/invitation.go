package query

import "time"

const ClaimLeaseDuration = 45 * time.Second

const (
	Claim = `
		UPDATE identity.invitations
		SET lease_until = ?, attempts = attempts + 1
		WHERE id = (
			SELECT id
			FROM identity.invitations
			WHERE sent_at IS NULL AND suppressed_at IS NULL
			  AND next_attempt_at <= ?
			  AND (lease_until IS NULL OR lease_until < ?)
			ORDER BY next_attempt_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING *
	`
	Delivered = "UPDATE identity.invitations SET sent_at = ?, lease_until = NULL WHERE id = ? AND sent_at IS NULL AND suppressed_at IS NULL AND lease_until IS NOT NULL RETURNING *"
	Retry     = "UPDATE identity.invitations SET next_attempt_at = ?, lease_until = NULL WHERE id = ? AND sent_at IS NULL AND suppressed_at IS NULL AND lease_until IS NOT NULL RETURNING *"
	LockClaim = `
		SELECT id FROM identity.invitations
		WHERE id = ? AND attempts = ? AND lease_until > ?
		  AND sent_at IS NULL AND suppressed_at IS NULL
		FOR UPDATE
	`
	Suppress         = "UPDATE identity.invitations SET suppressed_at = ?, suppression_reason = ?, lease_until = NULL WHERE id = ? AND attempts = ? AND sent_at IS NULL AND suppressed_at IS NULL RETURNING *"
	RecentSetup      = "SELECT EXISTS (SELECT 1 FROM identity.invitations WHERE account_id = ? AND purpose = 'ACCOUNT_SETUP' AND created_at > ?) AS recent"
	ListDeliveryPage = `
SELECT i.id::text AS delivery_id, i.account_id::text AS account_id,
       CASE WHEN i.purpose IN ('ACCOUNT_SETUP','PASSWORD_RESET') THEN i.purpose ELSE 'UNKNOWN' END AS purpose,
       i.sent_at, i.suppressed_at, i.suppression_reason, i.lease_until
FROM identity.invitations i JOIN identity.account_memberships m ON m.account_id = i.account_id AND m.tenant_id = i.tenant_id
WHERE m.tenant_id = ? AND i.id > CAST(? AS uuid)
ORDER BY i.id LIMIT ?`
	AuditOwner = "SELECT tenant_id FROM identity.accounts WHERE account_id = ?"
)
