package policies

import "grovehub/libs/platform/session"

// IdentityProofFormat is provider-owned. Only these pre-session operations
// may translate a forwarded opaque proof into a controller credential.
func IdentityProofFormat(pattern string) (cookie, prefix string, required bool) {
	switch pattern {
	case "POST /identity/public/auth/refresh":
		return session.RefreshCookie, "", true
	case "GET /identity/public/auth/recovery/validate",
		"POST /identity/public/auth/recovery/exchange":
		return "", "Recovery", true
	case "GET /identity/public/auth/invitations/validate",
		"POST /identity/public/auth/invitations/exchange":
		return "", "Invitation", true
	case "GET /identity/public/auth/reset-password/status",
		"POST /identity/public/auth/reset-password":
		return session.ResetCookie, "", true
	case "GET /identity/public/accounts/setup/status",
		"POST /identity/public/accounts/setup":
		return session.SetupCookie, "", true
	default:
		return "", "", false
	}
}
