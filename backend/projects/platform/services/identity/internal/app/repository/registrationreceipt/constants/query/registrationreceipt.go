package query

const Find = `SELECT a.account_id::text AS account_id, a.person_gid::text AS person_gid, a.email, r.request_sha256
FROM identity.registration_receipts r JOIN identity.account_memberships m ON m.tenant_id = r.tenant_id AND m.account_id = r.account_id
JOIN identity.accounts a ON a.account_id = m.account_id
WHERE r.tenant_id = ? AND r.actor_id = ? AND r.idempotency_key = ?`

const Insert = `INSERT INTO identity.registration_receipts
(tenant_id, actor_id, idempotency_key, request_sha256, account_id, event_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`
