package cookies

import authconstants "grovehub/services/identity/internal/app/constants/authentication"

const (
	HeaderAuthorization = "Authorization"
	ProofSeparator      = " "
	HeaderCacheControl  = "Cache-Control"
	DirectiveNoStore    = "no-store"
	GrantMaxAge         = authconstants.GrantMaxAge
	SessionPath         = "/"
	RefreshPath         = "/identity/public/auth/refresh"
	ResetGrantPath      = "/identity/public/auth/reset-password"
	SetupGrantPath      = "/identity/public/accounts/setup"
)
