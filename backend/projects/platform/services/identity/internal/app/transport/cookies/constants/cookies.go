package constants

import authconstants "grovehub/services/identity/internal/app/constants/authentication"

const (
	HeaderAuthorization = "Authorization"
	ProofSeparator      = " "
	HeaderCacheControl  = "Cache-Control"
	DirectiveNoStore    = "no-store"
	ExpiredCookieMaxAge = -1
	GrantMaxAge         = authconstants.GrantMaxAge
	SessionPath         = "/"
	RefreshPath         = "/identity/public/auth/refresh"
	ResetGrantPath      = "/identity/public/auth/reset-password"
	SetupGrantPath      = "/identity/public/accounts/setup"
)
