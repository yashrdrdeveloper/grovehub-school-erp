package role

import (
	"context"
	"errors"

	coresearch "grovehub/libs/core/search"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	accountdto "grovehub/services/identity/internal/app/dto/account"

	"grovehub/services/identity/internal/app/entity"
)

var (
	ErrScopeRequired   = errors.New("role requires tenant scope")
	ErrInvalidDraft    = errors.New("invalid role draft")
	ErrNotFound        = errors.New("role not found")
	ErrConflict        = errors.New("role name already exists")
	ErrVersionConflict = errors.New("role version conflict")
)

// Draft cannot carry an active status, permissions or account assignments.
type Draft struct {
	TenantID    string
	ActorID     string
	Name        string
	Description string
}

// MetadataUpdate replaces metadata only; grants and lifecycle are untouched.
type MetadataUpdate struct {
	Draft
	RoleID  string
	Version int64
}

type PermissionSet struct {
	RoleID  string
	Version int64
	Codes   []authconstants.PermissionCode
}

type Detail struct {
	Role     entity.Role
	Personas []authconstants.PersonaCode
}

// Repository is internal persistence, not an authorization boundary.
// @Repository entity=Role
type Repository interface {
	CreateDraft(ctx context.Context, draft Draft) (Detail, error)
	FindByID(ctx context.Context, tenantID string, roleID string) (Detail, error)
	UpdateMetadata(ctx context.Context, update MetadataUpdate) (Detail, error)
	Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[Detail], error)
	Permissions(ctx context.Context, tenantID string, roleID string) (PermissionSet, error)
}

// ProvisioningRepository persists the Role entity for the project-owned first-grant flow.
type ProvisioningRepository interface {
	CreateProvisioningRole(ctx context.Context, value entity.Role) error
}

// PermissionReader is the read dependency of draft permission persistence.
type PermissionReader interface {
	Permissions(ctx context.Context, tenantID string, roleID string) (PermissionSet, error)
}

// LifecycleReader exposes only the projections required by role transitions.
type LifecycleReader interface {
	PermissionReader
	FindByID(ctx context.Context, tenantID string, roleID string) (Detail, error)
}

// CatalogReader lists active tenant roles. It does not authorize assignments.
type CatalogReader interface {
	ListActive(ctx context.Context, tenantID string) ([]accountdto.Role, error)
}

// CandidateLocker holds Role rows stable while an assignment workflow validates them.
type CandidateLocker interface {
	LockCandidates(ctx context.Context, tenantID string, roleIDs []string) error
}

type TenantCounter interface {
	CountByTenant(ctx context.Context, tenantID string) (int64, error)
}

var (
	ErrInvalidPermissions = errors.New("invalid or unavailable role permission set")
	ErrLiveRole           = errors.New("role is active or assigned; approved authority execution required")
)

type DraftPermissionUpdate struct {
	TenantID string
	ActorID  string
	RoleID   string
	Version  int64
	Codes    []authconstants.PermissionCode
}

var (
	ErrInvalidTransition = errors.New("invalid role lifecycle transition")
	ErrAssigned          = errors.New("role has account assignments")
	ErrNotReady          = errors.New("role is not ready for activation")
)

type Transition struct {
	TenantID string
	ActorID  string
	RoleID   string
	Version  int64
	Before   domainconstants.RoleStatus
	Status   domainconstants.RoleStatus
}

type State struct {
	Status  domainconstants.RoleStatus
	Version int64
}

type StateLocker interface {
	LockState(ctx context.Context, tenantID, roleID string) (State, error)
}

type DraftPermissionVersionWriter interface {
	AdvancePermissionVersion(ctx context.Context, update DraftPermissionUpdate) error
}

type LifecycleWriter interface {
	Transition(ctx context.Context, request Transition) error
}
