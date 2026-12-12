package accountrole

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
)

var (
	ErrScopeRequired     = errors.New("account role lookup requires tenant scope")
	ErrNotFound          = errors.New("account or role not found")
	ErrInvalidAssignment = apperrors.ErrInvalidAssignment
	ErrIneligible        = errors.New("account or role is ineligible for assignment")
	ErrVersionConflict   = errors.New("account role assignment version conflict")
)

type Assignment struct {
	AccountID        string
	Status           domainconstants.AccountStatus
	Version          int64
	PrimaryRoleID    string
	SecondaryRoleIDs []string
}

type Candidate struct {
	RoleID  string
	Status  domainconstants.RoleStatus
	Version int64
	Codes   []authconstants.PermissionCode
}

// @Repository entity=AccountRole
type Repository interface {
	Find(ctx context.Context, tenantID string, accountID string) (Assignment, error)
	Candidates(ctx context.Context, tenantID string, roleIDs []string) ([]Candidate, error)
}

type ProvisioningRepository interface {
	CreatePrimary(ctx context.Context, value entity.AccountRole) error
	CreateSecondary(ctx context.Context, value entity.AccountRole) error
}

// AssignmentWriter persists AccountRole rows only; Account version changes are
// owned by the Account repository and coordinated by the service operation.
type AssignmentWriter interface {
	ReplaceAssignments(ctx context.Context, tenantID, accountID, actorID, primaryRoleID string, secondaryRoleIDs []string) error
}

type TenantCounter interface {
	CountByTenant(ctx context.Context, tenantID string) (int64, error)
}

type AdministratorCounter interface {
	CountAdministrators(ctx context.Context, tenantID, featureCode string, permissionCodes []string) (int64, error)
}

type AssignmentCounts struct {
	Primary   int64 `gorm:"column:primary_count"`
	Secondary int64 `gorm:"column:secondary_count"`
}
type AssignmentReader interface {
	CountForAccount(ctx context.Context, tenantID, accountID string) (AssignmentCounts, error)
}

type RoleAssignmentCounter interface {
	CountForRole(ctx context.Context, tenantID, roleID string) (int64, error)
}
type RoleVersion struct {
	RoleID  string
	Version int64
}

type Replacement struct {
	TenantID         string
	ActorID          string
	AccountID        string
	Version          int64
	PrimaryRoleID    string
	SecondaryRoleIDs []string
	RoleVersions     []RoleVersion
}
