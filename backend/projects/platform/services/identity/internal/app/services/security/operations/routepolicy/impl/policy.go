package impl

import (
	"context"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
	routepolicyhelpers "grovehub/services/identity/internal/app/services/security/operations/routepolicy/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Policy struct {
	authorizer  authorization.Service
	execution   routepolicy.ExecutionGate
	tenantCheck platformsession.TenantCheck
}

var _ routepolicy.Authorizer = (*Policy)(nil)

func New(authorizer authorization.Service) routepolicy.Authorizer {
	return NewWithExecution(authorizer, nil, nil)
}

func NewWithExecution(authorizer authorization.Service, gate routepolicy.ExecutionGate, check platformsession.TenantCheck) routepolicy.Authorizer {
	return &Policy{authorizer: authorizer, execution: gate, tenantCheck: check}
}

func (policy *Policy) Authorize(ctx context.Context, pattern string) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}
	if utils.IsNull(policy) {
		return authorization.ErrUnavailable
	}
	rule, known := routepolicyhelpers.Lookup(pattern)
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
	case routepolicyconstants.AuthLogout, routepolicyconstants.AuthLogoutAll, routepolicyconstants.AuthRevokeSession:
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
		case routepolicyconstants.ApprovalExecute:
			return policy.execution.Require(ctx)
		case routepolicyconstants.AccountCreate, routepolicyconstants.AccountResend, routepolicyconstants.AccountUpdate:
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
	if utils.IsNull(policy.authorizer) {
		return authorization.ErrUnavailable
	}
	return policy.authorizer.Require(ctx, rule.Permission)
}
