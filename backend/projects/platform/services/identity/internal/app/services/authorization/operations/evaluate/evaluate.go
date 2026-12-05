// Package evaluate implements the pure tenant RBAC decision. Repository
// hydration and route/resource authorization must use this decision explicitly.
package evaluate

import (
	"context"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
)

func Allowed(ctx context.Context, requested permission.Code, snapshot authorizationrepo.Snapshot) bool {
	if utils.IsNull(ctx) {
		return false
	}

	principal, verified := platformsession.PrincipalFrom(ctx)
	if !verified {
		return false
	}
	return AllowedFor(principal.AccountID, principal.TenantID, requested, snapshot)
}

// AllowedFor evaluates a database-loaded identity, not a browser credential.
// Only trusted callers may supply the subject; it never authenticates a session.
func AllowedFor(accountID string, tenantID string, requested permission.Code, snapshot authorizationrepo.Snapshot) bool {
	if utils.IsEmpty(accountID) || utils.IsEmpty(tenantID) || utils.IsNotEqual(tenantID, snapshot.TenantID) || utils.IsNotEqual(accountID, snapshot.AccountID) || utils.IsNotEqual(snapshot.Status, entity.Active) {
		return false
	}

	return registeredAndEntitled(requested, snapshot) && heldByActiveRole(tenantID, requested, snapshot)
}
