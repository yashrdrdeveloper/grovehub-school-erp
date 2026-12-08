package accountrole

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	apperrors "grovehub/services/identity/internal/app/errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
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

type Repository interface {
	Find(ctx context.Context, tenantID string, accountID string) (Assignment, error)
	Candidates(ctx context.Context, tenantID string, roleIDs []string) ([]Candidate, error)
}
