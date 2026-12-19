package query

// AccountProjection reads role assignments from their authoritative relation.
// Inactive assignments remain visible as assignments, not effective grants.
const AccountProjection = `a.account_id, a.person_gid, a.tenant_id, a.username, a.email,
a.phone, a.status, a.version, a.search_details, a.created_at, a.updated_at,
a.registration_idempotency_key, a.registration_request_hash,
(SELECT ar.role_id::text FROM identity.account_roles ar
 WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.account_id AND ar.assignment_type = 'PRIMARY') AS primary_role_id,
COALESCE((SELECT json_agg(ar.role_id::text ORDER BY ar.role_id)::jsonb
 FROM identity.account_roles ar
 WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.account_id AND ar.assignment_type = 'SECONDARY'), '[]'::jsonb) AS secondary_role_ids`

const MembershipProjection = `a.account_id, a.person_gid, m.tenant_id, a.username, a.email,
a.phone, m.status, a.version, a.search_details, a.created_at, a.updated_at,
a.registration_idempotency_key, a.registration_request_hash,
(SELECT ar.role_id::text FROM identity.account_roles ar
 WHERE ar.tenant_id = m.tenant_id AND ar.account_id = a.account_id AND ar.assignment_type = 'PRIMARY') AS primary_role_id,
COALESCE((SELECT json_agg(ar.role_id::text ORDER BY ar.role_id)::jsonb
 FROM identity.account_roles ar
 WHERE ar.tenant_id = m.tenant_id AND ar.account_id = a.account_id AND ar.assignment_type = 'SECONDARY'), '[]'::jsonb) AS secondary_role_ids`

const AdvanceRoleAssignmentVersion = `UPDATE identity.accounts SET version = version + 1, updated_at = now()
WHERE account_id = ? AND version = ? AND status IN ('ACTIVE', 'PENDING_SETUP')
AND EXISTS (SELECT 1 FROM identity.account_memberships m WHERE m.tenant_id = ? AND m.account_id = identity.accounts.account_id AND m.status = 'ACTIVE')`

const LockForRoleAssignment = `SELECT a.account_id FROM identity.accounts a
JOIN identity.account_memberships m ON m.account_id = a.account_id
WHERE m.tenant_id = ? AND a.account_id = ? FOR UPDATE OF a`

const CountByTenant = `SELECT count(*) FROM identity.account_memberships WHERE tenant_id = ?`

const LockProvisioningAccount = `SELECT a.version FROM identity.accounts a
JOIN identity.account_memberships m ON m.account_id = a.account_id
WHERE m.tenant_id = ? AND a.account_id = ? AND a.status = 'ACTIVE' AND m.status = 'ACTIVE' FOR UPDATE OF a`

const (
	AccountTable           = "identity.accounts AS a"
	MembershipAccountTable = "identity.accounts AS a JOIN identity.account_memberships AS m ON m.account_id = a.account_id"
	SearchTenant           = "m.tenant_id = ?"
	SearchProjection       = "(?) AS a"
	SearchCount            = "COUNT(*)"
	UpdateVersionPredicate = "account_id = ? AND version = ?"
	FindID                 = "a.account_id"
	FindEmail              = "a.email"
	FindUsername           = "lower(a.username)"
	FindPerson             = "a.person_gid"
	FindIdempotencyKey     = "a.registration_idempotency_key"
	EqualityPredicate      = " = ?"
)

const (
	ColumnUsername      = "username"
	ColumnEmail         = "email"
	ColumnStatus        = "status"
	ColumnVersion       = "version"
	ColumnSearchDetails = "search_details"
	ColumnUpdatedAt     = "updated_at"
)
