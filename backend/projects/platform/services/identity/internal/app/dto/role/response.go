package role

import (
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Detail struct {
	RoleID      string                      `json:"roleId"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Status      string                      `json:"status"`
	Personas    []authconstants.PersonaCode `json:"personas"`
	Version     int64                       `json:"version"`
	CreatedAt   time.Time                   `json:"createdAt"`
	UpdatedAt   time.Time                   `json:"updatedAt"`
}

type PermissionSet struct {
	RoleID  string                         `json:"roleId"`
	Version int64                          `json:"version"`
	Codes   []authconstants.PermissionCode `json:"permissionCodes"`
}

type PermissionPreview struct {
	RoleID           string                         `json:"roleId"`
	Version          int64                          `json:"version"`
	Added            []authconstants.PermissionCode `json:"added"`
	Removed          []authconstants.PermissionCode `json:"removed"`
	ApprovalRequired bool                           `json:"approvalRequired"`
}
