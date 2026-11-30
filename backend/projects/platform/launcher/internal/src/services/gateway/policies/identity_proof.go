package policies

import "grovehub/libs/platform/session"

// IdentityProofFormat is provider-owned. Only these pre-session operations
// may translate a forwarded opaque proof into a controller credential.
func IdentityProofFormat(pattern string) (cookie, prefix string, required bool) {
	switch pattern {
	case "POST /identity/restricted/auth/refresh":
		return session.RefreshCookie, "", true
	case "GET /identity/restricted/auth/recovery/validate",
		"POST /identity/restricted/auth/recovery/exchange":
		return "", "Recovery", true
	case "GET /identity/restricted/auth/invitations/validate",
		"POST /identity/restricted/auth/invitations/exchange":
		return "", "Invitation", true
	case "GET /identity/restricted/auth/reset-password/status",
		"POST /identity/restricted/auth/reset-password":
		return session.ResetCookie, "", true
	case "GET /identity/restricted/accounts/setup/status",
		"POST /identity/restricted/accounts/setup":
		return session.SetupCookie, "", true
	default:
		return "", "", false
	}
}
