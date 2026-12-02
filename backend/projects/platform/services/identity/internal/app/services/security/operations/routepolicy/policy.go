// Package routepolicy owns the Identity protected-route permission inventory.
package routepolicy

import (
	"context"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// Authorizer is the route authorization contract used by runtime and services.
type Authorizer interface {
	Authorize(ctx context.Context, pattern string) error
}

// ExecutionGate guards operations that require recent, scoped authentication.
type ExecutionGate interface {
	Require(ctx context.Context) error
}

type Policy struct {
	authorizer  authorization.Service
	execution   ExecutionGate
	tenantCheck platformsession.TenantCheck
}

var _ Authorizer = (*Policy)(nil)

func New(authorizer authorization.Service) *Policy {
	return NewWithExecution(authorizer, nil)
}

func NewWithExecution(authorizer authorization.Service, gate ExecutionGate, checks ...platformsession.TenantCheck) *Policy {
	policy := &Policy{authorizer: authorizer, execution: gate}
	if len(checks) == 1 {
		policy.tenantCheck = checks[0]
	}
	return policy
}

func (policy *Policy) Authorize(ctx context.Context, pattern string) error {
	rule, known := Lookup(pattern)
	if !known {
		return authorization.ErrForbidden
	}
	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	// Preserve cleanup even if the tenant is disabled or the registry is unavailable.
	// All other protected operations, including in-process account clients and
	// Audit authorization, must use the original session generation.
	switch pattern {
	case "POST /identity/protected/auth/logout", "POST /identity/protected/auth/logout-all", "DELETE /identity/protected/auth/sessions/{sessionId}":
		return nil
	}
	ctx = platformsession.WithTenantCheck(ctx, policy.tenantCheck)
	if platformsession.CheckTenantSession(ctx, actor.TenantID, actor.SessionGeneration) != nil {
		return authorization.ErrForbidden
	}
	if rule.SelfService {
		return nil
	}
	if utils.IsEmpty(actor.TenantID) {
		return principal.ErrTenantForbidden
	}
	if rule.BlockedUntilCutover {
		if utils.IsNull(policy.execution) {
			return authorization.ErrForbidden
		}
		switch pattern {
		case "POST /identity/protected/approvals/{requestId}/execute":
			return policy.execution.Require(ctx)
		case "POST /identity/protected/accounts", "POST /identity/protected/accounts/{accountId}/resend-invitation", "PATCH /identity/protected/accounts/{accountId}":
			if err := policy.execution.Require(ctx); err != nil {
				return err
			}
		default:
			return authorization.ErrForbidden
		}
	}
	if rule.ScopedRead || rule.ScopedMutation {
		// The owning approval service enforces live request-specific authority.
		return nil
	}
	if policy.authorizer == nil {
		return authorization.ErrUnavailable
	}
	return policy.authorizer.Require(ctx, rule.Permission)
}
