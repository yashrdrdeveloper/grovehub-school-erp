package query

const (
	ByPersonGID       = "person_gid = ?"
	ByPersonGIDs      = "person_gid IN ?"
	ByContactIdentity = "(type = ? AND normalized_value = ?)"
	ContactOrder      = "person_gid, type, is_primary DESC, normalized_value"
	LockUpdate        = "UPDATE"
	NotPrefix         = "NOT ("
	PredicateSuffix   = ")"
)

const (
	ColumnPersonGID       = "person_gid"
	ColumnType            = "type"
	ColumnNormalizedValue = "normalized_value"
	ColumnValue           = "value"
	ColumnIsPrimary       = "is_primary"
	ColumnIsVerified      = "is_verified"
	ColumnUpdatedAt       = "updated_at"
)
