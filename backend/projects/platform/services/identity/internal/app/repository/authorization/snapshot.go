package authorization

import (
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
)

type RoleGrant struct {
	RoleID      string
	TenantID    string
	Active      bool
	Permissions []authconstants.PermissionCode
}

type PermissionState struct {
	ProjectID string
	Active    bool
	Feature   authconstants.FeatureCode
}

type FeatureState struct {
	Active  bool
	Enabled bool
}

// Snapshot is the authoritative account and its registered role grants from one database read.
// It must not be populated from an untrusted request.
type Snapshot struct {
	ProjectID   string
	AccountID   string
	TenantID    string
	Status      domainconstants.AccountStatus
	Roles       []RoleGrant
	Permissions map[authconstants.PermissionCode]PermissionState
	Features    map[authconstants.FeatureCode]FeatureState
}
