package role

import (
	"context"
	"errors"

	coresearch "grovehub/libs/core/search"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"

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
	Personas    []authconstants.PersonaCode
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

// PermissionReader is the read dependency of draft permission persistence.
type PermissionReader interface {
	Permissions(ctx context.Context, tenantID string, roleID string) (PermissionSet, error)
}

// LifecycleReader exposes only the projections required by role transitions.
type LifecycleReader interface {
	PermissionReader
	FindByID(ctx context.Context, tenantID string, roleID string) (Detail, error)
}
