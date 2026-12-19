package query

const (
	LockAccountStatus = `SELECT a.status FROM identity.accounts a
  JOIN identity.account_memberships m ON m.account_id = a.account_id
  WHERE a.account_id = ? AND m.tenant_id = ? AND m.status = 'ACTIVE' FOR SHARE OF a, m`
	FindAccess        = "access_hash = ? AND revoked_at IS NULL AND access_expires_at > ?"
	FindRefresh       = "refresh_hash = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	Rotate            = "session_id = ? AND refresh_hash = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	Reauthenticate    = "session_id = ? AND revoked_at IS NULL"
	ListActive        = "account_id = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	SessionGeneration = "tenant_id = ? AND session_generation = ?"
	ListOrder         = "created_at DESC"
	Revoke            = "account_id = ? AND session_id = ? AND revoked_at IS NULL"
	RevokeGeneration  = "tenant_id = ? AND session_generation = ?"
	RevokeAll         = "account_id = ? AND revoked_at IS NULL"
	LockActive        = "account_id = ? AND session_id = ? AND revoked_at IS NULL AND access_expires_at > ? AND refresh_expires_at > ?"
	FindDelegated     = "session_id = ? AND revoked_at IS NULL AND access_expires_at > ? AND refresh_expires_at > ?"
	ListTenants       = `
  SELECT DISTINCT s.tenant_id
  FROM identity.sessions s
  WHERE s.tenant_id > ? AND s.revoked_at IS NULL
    AND s.refresh_expires_at > now() AND s.tenant_id IS NOT NULL
  ORDER BY s.tenant_id LIMIT ?`
	RevokeBefore = `
  UPDATE identity.sessions SET revoked_at = now(), updated_at = now()
  WHERE tenant_id = ? AND revoked_at IS NULL AND session_generation < ?`
)

const (
	ColumnAccessHash        = "access_hash"
	ColumnRefreshHash       = "refresh_hash"
	ColumnAccessExpiresAt   = "access_expires_at"
	ColumnUpdatedAt         = "updated_at"
	ColumnReauthenticatedAt = "reauthenticated_at"
	ColumnRevokedAt         = "revoked_at"
)
