package constants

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

const (
	AccountTable             = "identity.accounts AS a"
	SearchTenant             = "a.tenant_id = ?"
	SearchProjection         = "(?) AS a"
	SearchCount              = "COUNT(*)"
	UpdateVersionPredicate   = "account_id = ? AND tenant_id IS NOT DISTINCT FROM ? AND version = ?"
	FindID                   = "a.account_id"
	FindEmail                = "a.email"
	FindUsername             = "lower(a.username)"
	FindPerson               = "a.person_gid"
	FindIdempotencyKey       = "a.registration_idempotency_key"
	EqualityPredicate        = " = ?"
	VersionPredecessorOffset = 1
)

const (
	ColumnUsername      = "username"
	ColumnEmail         = "email"
	ColumnStatus        = "status"
	ColumnVersion       = "version"
	ColumnSearchDetails = "search_details"
	ColumnUpdatedAt     = "updated_at"
)
