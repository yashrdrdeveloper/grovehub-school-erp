package query

const (
	SearchDetailsExpression  = "p.search_details"
	CursorExpression         = "p.gid"
	GIDTextExpression        = "p.gid::text"
	FirstNameExpression      = "LOWER(p.first_name)"
	MiddleNameExpression     = "LOWER(COALESCE(p.middle_name, ''))"
	LastNameExpression       = "LOWER(p.last_name)"
	StatusExpression         = "p.status"
	CreatedAtExpression      = "p.created_at"
	UpdatedAtExpression      = "p.updated_at"
	PrimaryContactCondition  = "contact.is_primary = "
	VerifiedContactCondition = "contact.is_verified = "
	ContactParentCondition   = "contact.person_gid = p.gid"
	ContactValueExpression   = "contact.normalized_value"
	ContactTypeCondition     = "contact.type = "
	ContactAlias             = "contact"
)
