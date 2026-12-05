package role

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

type PermissionSet struct {
	RoleID  string            `json:"roleId"`
	Version int64             `json:"version"`
	Codes   []authconstants.PermissionCode `json:"permissionCodes"`
}

type PreviewPermissions struct {
	Version int64             `json:"version"`
	Codes   []authconstants.PermissionCode `json:"permissionCodes"`
}

type PermissionPreview struct {
	RoleID           string            `json:"roleId"`
	Version          int64             `json:"version"`
	Added            []authconstants.PermissionCode `json:"added"`
	Removed          []authconstants.PermissionCode `json:"removed"`
	ApprovalRequired bool              `json:"approvalRequired"`
}
