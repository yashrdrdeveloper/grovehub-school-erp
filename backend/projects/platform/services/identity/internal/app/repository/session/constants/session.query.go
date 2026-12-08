package constants

const (
	TenantSessionBatchLimit = 100
	LockAccountStatus       = "SELECT status FROM identity.accounts WHERE account_id = ? FOR SHARE"
	FindAccess              = "access_hash = ? AND revoked_at IS NULL AND access_expires_at > ?"
	FindRefresh             = "refresh_hash = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	Rotate                  = "session_id = ? AND refresh_hash = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	Reauthenticate          = "session_id = ? AND revoked_at IS NULL"
	ListActive              = "account_id = ? AND revoked_at IS NULL AND refresh_expires_at > ?"
	SessionGeneration       = "session_generation = ?"
	ListOrder               = "created_at DESC"
	Revoke                  = "account_id = ? AND session_id = ? AND revoked_at IS NULL"
	RevokeGeneration        = "session_generation = ?"
	RevokeAll               = "account_id = ? AND revoked_at IS NULL"
	LockActive              = "account_id = ? AND session_id = ? AND revoked_at IS NULL AND access_expires_at > ? AND refresh_expires_at > ?"
	FindDelegated           = "session_id = ? AND revoked_at IS NULL AND access_expires_at > ? AND refresh_expires_at > ?"
	ListTenants             = `
  SELECT DISTINCT a.tenant_id
  FROM identity.accounts a
  JOIN identity.sessions s ON s.account_id = a.account_id
  WHERE a.tenant_id > ? AND s.revoked_at IS NULL
    AND s.refresh_expires_at > now()
  ORDER BY a.tenant_id LIMIT ?`
	RevokeBefore = `
  UPDATE identity.sessions s SET revoked_at = now(), updated_at = now()
  FROM identity.accounts a
  WHERE s.account_id = a.account_id AND a.tenant_id = ?
    AND s.revoked_at IS NULL AND s.session_generation < ?`
)

const (
	ColumnAccessHash        = "access_hash"
	ColumnRefreshHash       = "refresh_hash"
	ColumnAccessExpiresAt   = "access_expires_at"
	ColumnUpdatedAt         = "updated_at"
	ColumnReauthenticatedAt = "reauthenticated_at"
	ColumnRevokedAt         = "revoked_at"
)
