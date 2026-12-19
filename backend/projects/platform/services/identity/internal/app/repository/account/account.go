package account

import (
	"context"

	coresearch "grovehub/libs/core/search"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
	"time"
)

var (
	ErrNotFound        = apperrors.ErrAccountNotFound
	ErrConflict        = apperrors.ErrAccountConflict
	ErrVersionConflict = apperrors.ErrAccountVersionConflict
)

// @Repository entity=Account
type Repository interface {
	Create(ctx context.Context, account entity.Account) error
	FindByID(ctx context.Context, accountID string) (entity.Account, error)
	FindByEmail(ctx context.Context, email string) (entity.Account, error)
	FindByUsername(ctx context.Context, username string) (entity.Account, error)
	FindByPersonGID(ctx context.Context, personGID string) (entity.Account, error)
	FindByIdempotencyKey(ctx context.Context, key string) (entity.Account, error)
	Update(ctx context.Context, account entity.Account) error
	Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error)
}

// Reader is the read-only account projection boundary.
type Reader interface {
	FindByID(ctx context.Context, accountID string) (entity.Account, error)
	Search(ctx context.Context, tenantID string, query coresearch.Query[string]) (coresearch.QueryResult[entity.Account], error)
}

// Creator persists one Account entity.
type Creator interface {
	Create(ctx context.Context, account entity.Account) error
}

// PersonAccountReader checks the global one-account-per-Person identity rule.
type PersonAccountReader interface {
	FindByPersonGID(ctx context.Context, personGID string) (entity.Account, error)
}

type VersionWriter interface {
	AdvanceRoleAssignmentVersion(ctx context.Context, tenantID, accountID string, version int64) error
}

// AssignmentLocker locks an Account row before replacing its owned role assignments.
type AssignmentLocker interface {
	LockForRoleAssignment(ctx context.Context, tenantID, accountID string) error
}

type TenantCounter interface {
	CountByTenant(ctx context.Context, tenantID string) (int64, error)
}

type TenantScopeReader interface {
	TenantIDs(ctx context.Context) ([]string, error)
}

type ProvisioningLocker interface {
	LockProvisioningAccount(ctx context.Context, tenantID, accountID string) (int64, error)
}
type MetadataUpdate struct {
	TenantID      string
	AccountID     string
	Version       int64
	Status        domainconstants.AccountStatus
	Username      string
	SearchDetails string
	UpdatedAt     time.Time
}

type MetadataWriter interface {
	UpdateMetadata(ctx context.Context, request MetadataUpdate) error
}

// SetupWriter is separate from admin lifecycle transitions: only the setup
// operation may activate a pending account after consuming its bound grant.
type SetupWriter interface {
	ActivateSetup(ctx context.Context, tenantID string, accountID string, version int64, at time.Time) error
}
type StatusChange struct {
	TenantID  string
	AccountID string
	Version   int64
	Before    domainconstants.AccountStatus
	After     domainconstants.AccountStatus
	UpdatedAt time.Time
}

// StatusWriter intentionally cannot change legacy or normalized role assignments.
type StatusWriter interface {
	ChangeStatus(ctx context.Context, request StatusChange) error
}
