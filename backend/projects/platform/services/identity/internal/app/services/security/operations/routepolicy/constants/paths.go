package constants

const (
	CapabilityMe           = "GET /identity/protected/capabilities/me"
	ApprovalLifecycle      = "POST /identity/protected/approvals/lifecycle"
	ApprovalApprove        = "POST /identity/protected/approvals/{requestId}/approve"
	ApprovalReject         = "POST /identity/protected/approvals/{requestId}/reject"
	ApprovalCancel         = "POST /identity/protected/approvals/{requestId}/cancel"
	RolePermissionPreview  = "POST /identity/protected/roles/{roleId}/permissions/preview"
	AccountRolePreview     = "POST /identity/protected/account-roles/{accountId}/preview"
	ApprovalHistorySearch  = "POST /identity/protected/approvals/history/search"
	ApprovalInboxSearch    = "POST /identity/protected/approvals/inbox/search"
	ApprovalInboxCount     = "GET /identity/protected/approvals/inbox/count"
	ApprovalRequestGet     = "GET /identity/protected/approvals/{requestId}"
	AuthenticationChange   = "POST /identity/protected/auth/change-password"
	AuthenticationReauth   = "POST /identity/protected/auth/reauthenticate"
	AuthenticationSessions = "GET /identity/protected/auth/sessions"
	AuthenticationMe       = "GET /identity/protected/auth/me"
)
