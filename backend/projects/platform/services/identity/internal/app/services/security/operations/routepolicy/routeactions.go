package routepolicy

const (
	AuthLogout        = "POST /identity/protected/auth/logout"
	AuthLogoutAll     = "POST /identity/protected/auth/logout-all"
	AuthRevokeSession = "DELETE /identity/protected/auth/sessions/{sessionId}"
	ApprovalExecute   = "POST /identity/protected/approvals/{requestId}/execute"
)
