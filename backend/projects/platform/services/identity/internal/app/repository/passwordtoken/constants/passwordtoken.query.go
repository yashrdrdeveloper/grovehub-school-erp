package constants

const (
	Consume             = `
		UPDATE identity.password_tokens
		SET used_at = ?
		WHERE token_hash = ?
		  AND purpose = ?
		  AND used_at IS NULL
		  AND expires_at > ?
		RETURNING account_id
	`
	Inspect             = "token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?"
	ReserveSetupAttempt = `
    UPDATE identity.password_tokens SET attempts = attempts + 1
    WHERE token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ? AND attempts < 2
  `
	Invalidate          = "account_id = ? AND purpose = ? AND used_at IS NULL"
	ReserveResetAttempt = `
		UPDATE identity.password_tokens SET attempts = attempts + 1
		WHERE token_hash = ? AND purpose = ? AND used_at IS NULL
		  AND expires_at > ? AND attempts < 2 AND account_version IS NOT NULL
	`
)
