package flows

import (
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Provision struct {
	Manifest rbacprovision.Manifest
	Operator string
	Digest   string

	PermissionIDs []string
	RoleID        string
	Result        rbacprovision.Result
}
