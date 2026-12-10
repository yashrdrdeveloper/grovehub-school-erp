// Package evaluate implements the pure tenant RBAC decision. Repository
// hydration and route/resource authorization must use this decision explicitly.
package evaluate

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate/helpers"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

func Allowed(ctx context.Context, requested authconstants.PermissionCode, snapshot authorizationrepo.Snapshot) bool {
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
func AllowedFor(accountID string, tenantID string, requested authconstants.PermissionCode, snapshot authorizationrepo.Snapshot) bool {
	if utils.IsEmpty(accountID) || utils.IsEmpty(tenantID) || utils.IsNotEqual(tenantID, snapshot.TenantID) || utils.IsNotEqual(accountID, snapshot.AccountID) || utils.IsNotEqual(snapshot.Status, domainconstants.Active) {
		return false
	}

	return helpers.RegisteredAndEntitled(requested, snapshot) && helpers.HeldByActiveRole(tenantID, requested, snapshot)
}
