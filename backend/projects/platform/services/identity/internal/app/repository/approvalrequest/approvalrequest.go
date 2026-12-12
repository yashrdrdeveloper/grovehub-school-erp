package approval

import (
	"context"
	"errors"

	coresearch "grovehub/libs/core/search"

	"grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/approval"

	apperrors "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
	"time"
)

var (
	ErrNotFound = errors.New("approval request not found")
	ErrPolicy   = apperrors.ErrInvalidApprovalPolicy
	ErrConflict = errors.New("approval request conflict")
	ErrInvalid  = apperrors.ErrInvalidApprovalRequest
)

type Step struct {
	Number     int
	Permission authconstants.PermissionCode
	RoleID     *string
}

type Policy struct {
	PolicyID string
	Steps    []Step
}

type ReviewRecord struct {
	RequesterID string
	ReviewerID  string
	Decision    approval.Decision
	Comment     string
	Step        int
	At          time.Time
}

// Repository is an internal persistence contract. Every mutation and its
// prerequisite reads must use the same tenant authority transaction.
// @Repository entity=ApprovalRequest
type Repository interface {
	Now(ctx context.Context) (time.Time, error)
	ActivePolicy(ctx context.Context, tenantID string, kind approval.RequestType) (Policy, error)
	FindByKey(ctx context.Context, tenantID string, requesterID string, key string) (entity.ApprovalRequest, error)
	Lock(ctx context.Context, tenantID string, requestID string) (entity.ApprovalRequest, error)
	Step(ctx context.Context, tenantID string, requestID string, number int) (Step, error)
	Decisions(ctx context.Context, tenantID string, requestID string) ([]ReviewRecord, error)
	Insert(ctx context.Context, request entity.ApprovalRequest) error
	Advance(ctx context.Context, before entity.ApprovalRequest, next entity.ApprovalRequest) error
}
type EligibleGrant struct {
	RoleID     string                       `json:"role_id"`
	Permission authconstants.PermissionCode `json:"permission_code"`
}

// Visibility is constructed exclusively from a verified principal and live
// database-loaded grants. No HTTP input may populate this structure.
type Visibility struct {
	TenantID  string
	AccountID string
	Now       time.Time
	Grants    []EligibleGrant
	Inbox     bool
}

type Reader interface {
	Search(ctx context.Context, visibility Visibility, query coresearch.Query[string]) (coresearch.QueryResult[dto.Summary], error)
	CountInbox(ctx context.Context, visibility Visibility) (int64, error)
	Get(ctx context.Context, visibility Visibility, requestID string) (entity.ApprovalRequest, error)
}
