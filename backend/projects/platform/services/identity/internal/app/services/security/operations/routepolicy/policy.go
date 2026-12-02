// Package routepolicy owns the Identity protected-route permission inventory.
package routepolicy

import (
	"context"

	schoolgateway "grovehub/libs/platform/session"

	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/approval/operations/cutover"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Rule struct {
	Permission          permission.Code
	SelfService         bool
	BlockedUntilCutover bool
	ScopedRead          bool
	ScopedMutation      bool
}

func Lookup(pattern string) (Rule, bool) {
	rules := map[string]Rule{
		"POST /audit/protected/search":                                    {ScopedRead: true},
		"AUDIT tenant search":                                             {Permission: permission.AuditView},
		"POST /identity/protected/roles":                                  {Permission: permission.RoleCreate},
		"PATCH /identity/protected/roles/{roleId}":                        {Permission: permission.RoleUpdate},
		"GET /identity/protected/capabilities/me":                         {ScopedRead: true},
		"GET /identity/protected/capabilities/permissions":                {Permission: permission.PermissionView},
		"POST /identity/protected/approvals/lifecycle":                    {ScopedMutation: true},
		"POST /identity/protected/approvals/permissions":                  {Permission: permission.RolePermissionManage},
		"POST /identity/protected/approvals/assignments":                  {Permission: permission.AccountRoleAssign},
		"POST /identity/protected/approvals/{requestId}/approve":          {ScopedMutation: true},
		"POST /identity/protected/approvals/{requestId}/reject":           {ScopedMutation: true},
		"POST /identity/protected/approvals/{requestId}/cancel":           {ScopedMutation: true},
		"POST /identity/protected/approvals/{requestId}/execute":          {BlockedUntilCutover: true},
		"POST /identity/protected/roles/search":                           {Permission: permission.RoleView},
		"GET /identity/protected/roles/{roleId}":                          {Permission: permission.RoleView},
		"GET /identity/protected/roles/{roleId}/permissions":              {Permission: permission.RolePermissionView},
		"POST /identity/protected/roles/{roleId}/permissions/preview":     {Permission: permission.RolePermissionManage},
		"GET /identity/protected/account-roles/{accountId}":               {Permission: permission.AccountRoleView},
		"POST /identity/protected/account-roles/{accountId}/preview":      {Permission: permission.AccountRoleAssign},
		"POST /identity/protected/approvals/history/search":               {ScopedRead: true},
		"POST /identity/protected/approvals/inbox/search":                 {ScopedRead: true},
		"GET /identity/protected/approvals/inbox/count":                   {ScopedRead: true},
		"GET /identity/protected/approvals/{requestId}":                   {ScopedRead: true},
		"POST /identity/protected/accounts":                               {Permission: permission.AccountCreate, BlockedUntilCutover: true},
		"POST /identity/protected/accounts/search":                        {Permission: permission.AccountSearch},
		"GET /identity/protected/accounts/roles":                          {Permission: permission.RoleView},
		"GET /identity/protected/accounts/{accountId}":                    {Permission: permission.AccountView},
		"GET /identity/protected/accounts/{accountId}/person":             {Permission: permission.AccountView},
		"PATCH /identity/protected/accounts/{accountId}":                  {Permission: permission.AccountUpdate, BlockedUntilCutover: true},
		"PATCH /identity/protected/accounts/{accountId}/suspend":          {Permission: permission.AccountSuspend, BlockedUntilCutover: true},
		"PATCH /identity/protected/accounts/{accountId}/activate":         {Permission: permission.AccountActivate, BlockedUntilCutover: true},
		"PATCH /identity/protected/accounts/{accountId}/deactivate":       {Permission: permission.AccountDeactivate, BlockedUntilCutover: true},
		"POST /identity/protected/accounts/{accountId}/resend-invitation": {Permission: permission.AccountResendInvitation, BlockedUntilCutover: true},
		"POST /identity/protected/auth/logout":                            {SelfService: true},
		"POST /identity/protected/auth/logout-all":                        {SelfService: true},
		"POST /identity/protected/auth/change-password":                   {SelfService: true},
		"POST /identity/protected/auth/reauthenticate":                    {SelfService: true},
		"GET /identity/protected/auth/sessions":                           {SelfService: true},
		"DELETE /identity/protected/auth/sessions/{sessionId}":            {SelfService: true},
		"GET /identity/protected/auth/me":                                 {SelfService: true},
	}
	rule, known := rules[pattern]
	return rule, known
}

type Policy struct {
	authorizer  authorization.Service
	execution   *cutover.Gate
	tenantCheck schoolgateway.TenantCheck
}

func New(authorizer authorization.Service) *Policy {
	return NewWithExecution(authorizer, nil)
}

func NewWithExecution(authorizer authorization.Service, gate *cutover.Gate, checks ...schoolgateway.TenantCheck) *Policy {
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
	// Preserve cleanup even if School is disabled or the registry is unavailable.
	// All other protected operations, including in-process account clients and
	// Audit authorization, must use the original session generation.
	switch pattern {
	case "POST /identity/protected/auth/logout", "POST /identity/protected/auth/logout-all", "DELETE /identity/protected/auth/sessions/{sessionId}":
		return nil
	}
	ctx = schoolgateway.WithTenantCheck(ctx, policy.tenantCheck)
	if schoolgateway.CheckTenantSession(ctx, actor.TenantID, actor.SessionGeneration) != nil {
		return authorization.ErrForbidden
	}
	if rule.SelfService {
		return nil
	}
	if actor.TenantID == "" {
		return principal.ErrTenantForbidden
	}
	if rule.BlockedUntilCutover {
		if policy.execution == nil {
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
