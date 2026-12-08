package accountrole

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
)

type Preview struct {
	AccountID        string        `json:"accountId"`
	Version          int64         `json:"version"`
	PrimaryRoleID    string        `json:"primaryRoleId"`
	SecondaryRoleIDs []string      `json:"secondaryRoleIds"`
	RoleVersions     []RoleVersion `json:"roleVersions"`
	ApprovalRequired bool          `json:"approvalRequired"`
}

type Assignment struct {
	AccountID        string                        `json:"accountId"`
	Status           domainconstants.AccountStatus `json:"status"`
	Version          int64                         `json:"version"`
	PrimaryRoleID    string                        `json:"primaryRoleId"`
	SecondaryRoleIDs []string                      `json:"secondaryRoleIds"`
}
