package constants

const (
	Find                     = "account_id = ?"
	Update                   = "account_id = ? AND version = ?"
	VersionPredecessorOffset = 1
)

const (
	ColumnPasswordHash      = "password_hash"
	ColumnPasswordChangedAt = "password_changed_at"
	ColumnVersion           = "version"
	ColumnUpdatedAt         = "updated_at"
)
