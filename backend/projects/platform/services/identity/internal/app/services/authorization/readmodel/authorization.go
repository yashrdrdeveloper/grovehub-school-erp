package authorization

import (
	"context"
	"errors"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
)

var (
	ErrScopeRequired   = errors.New("authorization snapshot requires tenant and account scope")
	ErrNotFound        = errors.New("authorization account not found")
	ErrInvalidSnapshot = errors.New("inconsistent authorization snapshot")
)

// Repository loads authorization state, not a permission decision.
type Repository interface {
	LoadSnapshot(ctx context.Context, tenantID string, accountID string) (Snapshot, error)
}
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
