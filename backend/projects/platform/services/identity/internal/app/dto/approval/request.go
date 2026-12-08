package approval

import (
	"grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	accountrole "grovehub/services/identity/internal/app/dto/accountrole"
)

// LifecycleIntent is the first supported typed owner contract. The target
// version is part of the reviewed payload and cannot be changed by a reviewer.
type LifecycleIntent struct {
	TargetID string `json:"targetId"`
	Version  int64  `json:"version"`
	Action   string `json:"action"`
}

type CreateLifecycle struct {
	Type           approval.RequestType `json:"type"`
	Intent         LifecycleIntent      `json:"intent"`
	Reason         string               `json:"reason"`
	IdempotencyKey string               `json:"-"`
}

type Review struct {
	RequestID string            `json:"requestId"`
	Version   int64             `json:"version"`
	Decision  approval.Decision `json:"decision"`
	Comment   string            `json:"comment"`
}

type PermissionIntent struct {
	RoleID  string                         `json:"roleId"`
	Version int64                          `json:"version"`
	Codes   []authconstants.PermissionCode `json:"permissionCodes"`
}

type AssignmentIntent struct {
	AccountID        string                    `json:"accountId"`
	Version          int64                     `json:"version"`
	PrimaryRoleID    string                    `json:"primaryRoleId"`
	SecondaryRoleIDs []string                  `json:"secondaryRoleIds"`
	RoleVersions     []accountrole.RoleVersion `json:"roleVersions"`
}

type CreatePermissions struct {
	Intent         PermissionIntent `json:"intent"`
	Reason         string           `json:"reason"`
	IdempotencyKey string           `json:"-"`
}

type CreateAssignment struct {
	Intent         AssignmentIntent `json:"intent"`
	Reason         string           `json:"reason"`
	IdempotencyKey string           `json:"-"`
}

type DecisionBody struct {
	Version int64  `json:"version"`
	Comment string `json:"comment"`
}

type VersionBody struct {
	Version int64 `json:"version"`
}
