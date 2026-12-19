package account

import "time"

type Account struct {
	AccountID        string          `json:"accountId"`
	PersonGID        string          `json:"personGid"`
	Username         *string         `json:"username"`
	PrimaryRoleID    *string         `json:"primaryRoleId"`
	SecondaryRoleIDs []string        `json:"secondaryRoleIds"`
	Email            string          `json:"email"`
	Status           string          `json:"status"`
	Version          int64           `json:"version"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	Projects         []ProjectAccess `json:"projects,omitempty"`
}

type ProjectAccess struct {
	ProjectID string `json:"projectId"`
	TenantID  string `json:"tenantId"`
}

type InvitationStatus struct {
	Status string `json:"status"`
}

type CreateResult struct {
	AccountID  string           `json:"accountId"`
	PersonGID  string           `json:"personGid"`
	Email      string           `json:"email"`
	Status     string           `json:"status"`
	Invitation InvitationStatus `json:"invitation"`
}

type SetupResult struct {
	AccountID      string `json:"accountId"`
	PersonGID      string `json:"personGid"`
	Status         string `json:"status"`
	SetupCompleted bool   `json:"setupCompleted"`
}

type SetupStatusResult struct {
	Verified  bool `json:"verified"`
	ExpiresIn int  `json:"expiresIn"`
}

// ResendResult preserves the existing invitation response wire contract.
type ResendResult struct {
	AccountID        string `json:"accountId"`
	InvitationStatus string `json:"invitationStatus"`
}

// PersonProfile is intentionally limited to names and the authorized account's
// person reference. Global contacts and other memberships are not exposed.
type PersonProfile struct {
	PersonGID  string `json:"personGid"`
	FirstName  string `json:"firstName"`
	MiddleName string `json:"middleName,omitempty"`
	LastName   string `json:"lastName"`
}

// Role describes an assignable operational role, not an access permission.
type Role struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
