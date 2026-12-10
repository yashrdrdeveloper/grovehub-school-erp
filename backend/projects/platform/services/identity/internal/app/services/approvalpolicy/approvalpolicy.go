package approvalpolicy

import (
	"context"
	"errors"

	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var (
	ErrInvalid   = errors.New("invalid approval policy manifest")
	ErrConflict  = errors.New("approval policy version conflict")
	ErrReviewers = errors.New("insufficient eligible independent reviewers")
)

type Step struct {
	Permission authconstants.PermissionCode `json:"permissionCode"`
	RoleID     *string                      `json:"roleId,omitempty"`
}

type Revision struct {
	Type            kind.RequestType `json:"requestType"`
	ExpectedVersion int64            `json:"expectedVersion"`
	Steps           []Step           `json:"steps"`
}

type Manifest struct {
	TenantID string     `json:"tenantId"`
	AuthorID string     `json:"authorId"`
	Policies []Revision `json:"policies"`
}

type Activated struct {
	Type     kind.RequestType `json:"requestType"`
	PolicyID string           `json:"policyId"`
	Version  int64            `json:"version"`
}

type Receipt struct {
	ReceiptID string      `json:"receiptId"`
	Policies  []Activated `json:"policies"`
}

// Provisioner is exclusively an offline operator persistence boundary.
type Provisioner interface {
	Apply(ctx context.Context, manifest Manifest, operatorID string, digest string) (Receipt, error)
}

// ErrNotReady indicates that the tenant's approval infrastructure is not usable.
var ErrNotReady = errors.New("tenant approval policy is not ready")

// Readiness checks initial provisioning, recovery authority and active policies.
// It does not replace operation-specific permission or approval validation.
type Readiness interface {
	Require(ctx context.Context, tenantID string) error
}
