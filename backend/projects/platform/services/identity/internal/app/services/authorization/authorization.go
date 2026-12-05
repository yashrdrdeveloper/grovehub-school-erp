package authorization

import (
	"context"
	"errors"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

var (
	ErrForbidden   = errors.New("permission forbidden")
	ErrUnavailable = errors.New("authorization unavailable")
)

// Service reads current authority for the verified actor. It does not trust a
// caller-supplied account, tenant, role or cached browser grant.
type Service interface {
	Require(ctx context.Context, requested authconstants.PermissionCode) error
	// Effective returns only live, registered tenant-delegable grants held by
	// the verified actor, including project ownership and feature entitlement.
	Effective(ctx context.Context) ([]authconstants.PermissionCode, error)
}
