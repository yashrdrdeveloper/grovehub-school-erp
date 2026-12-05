package impl_test

import (
	"context"
	cutoverimpl "grovehub/services/identity/internal/app/services/approval/operations/cutover/impl"
	"grovehub/services/identity/internal/app/services/security/principal"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	routepolicyimpl "grovehub/services/identity/internal/app/services/security/operations/routepolicy/impl"
)

type authorizer struct {
	code authconstants.PermissionCode
	err  error
}

func (auth *authorizer) Require(ctx context.Context, code authconstants.PermissionCode) error {
	auth.code = code
	return auth.err
}

func (auth *authorizer) Effective(ctx context.Context) ([]authconstants.PermissionCode, error) {
	return nil, auth.err
}

func TestRoutePolicy(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Identity Route Policy Suite")
}

var _ = Describe("Authorize", func() {
	It("requires live permissions for management reads and denies unknown and unsafe writes", func() {
		ctx := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", Admin: true})
		auth := &authorizer{err: authorization.ErrForbidden}
		policy := routepolicyimpl.New(auth)
		Expect(policy.Authorize(ctx, "GET /identity/protected/accounts/{accountId}")).To(MatchError(authorization.ErrForbidden))
		Expect(auth.code).To(Equal(authconstants.AccountView))
		auth.err = nil
		Expect(policy.Authorize(ctx, "POST /identity/protected/accounts/search")).To(Succeed())
		Expect(auth.code).To(Equal(authconstants.AccountSearch))
		Expect(policy.Authorize(ctx, "PATCH /identity/protected/accounts/{accountId}/suspend")).To(MatchError(authorization.ErrForbidden))
		Expect(policy.Authorize(ctx, "GET /identity/protected/unknown")).To(MatchError(authorization.ErrForbidden))
		Expect(policy.Authorize(ctx, "GET /identity/protected/auth/me")).To(Succeed())
		Expect(routepolicyimpl.New(nil).Authorize(ctx, "POST /identity/protected/accounts/search")).To(MatchError(authorization.ErrUnavailable))
	})
	It("requires authentication and never bypasses onboarding authorization", func() {
		policy := routepolicyimpl.New(nil)
		Expect(policy.Authorize(context.Background(), "GET /identity/protected/auth/me")).NotTo(Succeed())
		Expect(policy.Authorize(context.Background(), "POST /identity/protected/accounts")).NotTo(Succeed())
		ctx := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session"})
		Expect(policy.Authorize(ctx, "POST /identity/protected/accounts")).To(MatchError(authorization.ErrForbidden))
		Expect(policy.Authorize(ctx, "POST /identity/protected/unknown")).To(MatchError(authorization.ErrForbidden))
	})
})

var _ = Describe("RBAC read routes", func() {
	It("requires the exact capability for role and assignment reads and previews", func() {
		ctx := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", Admin: true})
		auth := &authorizer{}
		policy := routepolicyimpl.New(auth)
		for pattern, code := range map[string]authconstants.PermissionCode{
			"AUDIT tenant search":                                         authconstants.AuditView,
			"POST /identity/protected/roles/search":                       authconstants.RoleView,
			"GET /identity/protected/roles/{roleId}":                      authconstants.RoleView,
			"GET /identity/protected/roles/{roleId}/permissions":          authconstants.RolePermissionView,
			"POST /identity/protected/roles/{roleId}/permissions/preview": authconstants.RolePermissionManage,
			"GET /identity/protected/account-roles/{accountId}":           authconstants.AccountRoleView,
			"POST /identity/protected/account-roles/{accountId}/preview":  authconstants.AccountRoleAssign,
		} {
			Expect(policy.Authorize(ctx, pattern)).To(Succeed())
			Expect(auth.code).To(Equal(code))

		}
		Expect(policy.Authorize(ctx, "POST /identity/protected/roles")).To(Succeed())
		Expect(auth.code).To(Equal(authconstants.RoleCreate))
		Expect(policy.Authorize(ctx, "PATCH /identity/protected/roles/{roleId}")).To(Succeed())
		Expect(auth.code).To(Equal(authconstants.RoleUpdate))

		Expect(policy.Authorize(ctx, "DELETE /identity/protected/roles/{roleId}")).To(MatchError(authorization.ErrForbidden))
	})
	It("requires tenant authentication and service-level visibility for approval reads", func() {
		ctx := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session"})
		for _, pattern := range []string{
			"POST /audit/protected/search",
			"POST /identity/protected/approvals/history/search",
			"POST /identity/protected/approvals/inbox/search",
			"GET /identity/protected/approvals/inbox/count",
			"GET /identity/protected/approvals/{requestId}",
		} {
			Expect(routepolicyimpl.New(nil).Authorize(ctx, pattern)).To(Succeed())
			Expect(routepolicyimpl.New(nil).Authorize(context.Background(), pattern)).NotTo(Succeed())

		}
		Expect(routepolicyimpl.New(nil).Authorize(ctx, "POST /identity/protected/approvals/{requestId}/execute")).To(MatchError(authorization.ErrForbidden))
	})
})

var _ = Describe("Approval mutation routes", func() {
	It("allows strict authenticated request-specific operations, but keeps execution blocked", func() {
		ctx := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session"})
		auth := &authorizer{}
		policy := routepolicyimpl.New(auth)
		for _, path := range []string{"/lifecycle", "/{requestId}/approve", "/{requestId}/reject", "/{requestId}/cancel"} {
			pattern := "POST /identity/protected/approvals" + path
			Expect(policy.Authorize(ctx, pattern)).To(Succeed())
			Expect(policy.Authorize(context.Background(), pattern)).NotTo(Succeed())

		}
		Expect(policy.Authorize(ctx, "POST /identity/protected/approvals/permissions")).To(Succeed())
		Expect(auth.code).To(Equal(authconstants.RolePermissionManage))
		Expect(policy.Authorize(ctx, "POST /identity/protected/approvals/assignments")).To(Succeed())
		Expect(auth.code).To(Equal(authconstants.AccountRoleAssign))
		Expect(policy.Authorize(ctx, "POST /identity/protected/approvals/{requestId}/execute")).To(MatchError(authorization.ErrForbidden))

	})
})

var _ = Describe("Execution cutover", func() {
	It("allows only a verified tenant execution with recent authentication", func() {
		pattern := "POST /identity/protected/approvals/{requestId}/execute"
		now := time.Now().UTC()
		actor := schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", AuthenticatedAt: now}
		ctx := verifiedActor(actor)
		Expect(routepolicyimpl.NewWithExecution(nil, cutoverimpl.New(testTenantLookup("school")), nil).Authorize(ctx, pattern)).To(Succeed())
		Expect(routepolicyimpl.NewWithExecution(nil, cutoverimpl.New(nil), nil).Authorize(ctx, pattern)).To(MatchError(authorization.ErrForbidden))
		Expect(routepolicyimpl.NewWithExecution(nil, cutoverimpl.New(testTenantLookup("other")), nil).Authorize(ctx, pattern)).To(MatchError(authorization.ErrForbidden))

		actor.AuthenticatedAt = now.Add(-10 * time.Minute)
		Expect(routepolicyimpl.NewWithExecution(nil, cutoverimpl.New(testTenantLookup("school")), nil).Authorize(verifiedActor(actor), pattern)).To(MatchError(principal.ErrRecentAuthenticationRequired))
		Expect(routepolicyimpl.NewWithExecution(nil, cutoverimpl.New(testTenantLookup("school")), nil).Authorize(ctx, "PATCH /identity/protected/accounts/{accountId}/suspend")).To(MatchError(authorization.ErrForbidden))
	})
})

var _ = Describe("Onboarding cutover", func() {
	It("requires exact tenant, recent authentication and the operation permission", func() {
		actor := schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", AuthenticatedAt: time.Now().UTC()}
		ctx := verifiedActor(actor)
		auth := &authorizer{}
		for pattern, code := range map[string]authconstants.PermissionCode{
			"POST /identity/protected/accounts":                               authconstants.AccountCreate,
			"POST /identity/protected/accounts/{accountId}/resend-invitation": authconstants.AccountResendInvitation,
			"PATCH /identity/protected/accounts/{accountId}":                  authconstants.AccountUpdate,
		} {
			Expect(routepolicyimpl.NewWithExecution(auth, cutoverimpl.New(testTenantLookup("school")), nil).Authorize(ctx, pattern)).To(Succeed())
			Expect(auth.code).To(Equal(code))
			Expect(routepolicyimpl.NewWithExecution(auth, cutoverimpl.New(testTenantLookup("other")), nil).Authorize(ctx, pattern)).To(MatchError(authorization.ErrForbidden))
			Expect(routepolicyimpl.New(auth).Authorize(ctx, pattern)).To(MatchError(authorization.ErrForbidden))
		}
	})
})

func TestConfiguredTenantPolicyForDirectCallers(t *testing.T) {
	active, available := true, true
	generation := int64(2)
	calls := 0
	policy := routepolicyimpl.NewWithExecution(&authorizer{}, cutoverimpl.New(testTenantLookup("school")), func(_ context.Context, tenant string) (int64, error) {
		calls++
		if tenant != "school" || !active || !available {
			return 0, schoolgateway.ErrTenantDenied
		}
		return generation, nil
	})
	actor := schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", SessionGeneration: 2, AuthenticatedAt: time.Now().UTC()}
	ctx := verifiedActor(actor)
	paths := []string{
		"GET /identity/protected/auth/me",
		"GET /identity/protected/auth/sessions",
		"POST /identity/protected/auth/change-password",
		"GET /identity/protected/accounts/{accountId}",
		"GET /identity/protected/accounts/{accountId}/person",
		"POST /identity/protected/accounts/search",
		"POST /identity/protected/roles/search",
		"POST /identity/protected/approvals/{requestId}/execute",
		"POST /audit/protected/search",
		"AUDIT tenant search",
	}
	for _, path := range paths {
		if err := policy.Authorize(ctx, path); err != nil {
			t.Fatal(path, err)
		}
	}
	active = false
	for _, path := range paths {
		if err := policy.Authorize(ctx, path); err != authorization.ErrForbidden {
			t.Fatal("disabled tenant accepted", path, err)
		}
	}
	active = true
	generation++
	for _, path := range paths {
		if err := policy.Authorize(ctx, path); err != authorization.ErrForbidden {
			t.Fatal("stale session accepted", path, err)
		}
	}
	// A caller cannot override the configured policy with a permissive context.
	forged := schoolgateway.WithTenantCheck(ctx, func(context.Context, string) (int64, error) { return 2, nil })
	if err := policy.Authorize(forged, paths[0]); err != authorization.ErrForbidden {
		t.Fatal("caller policy overrode configuration", err)
	}
	actor.SessionGeneration = 3
	ctx = verifiedActor(actor)
	available = false
	if err := policy.Authorize(ctx, paths[0]); err != authorization.ErrForbidden {
		t.Fatal("unavailable registry accepted", err)
	}
	before := calls
	for _, path := range []string{"POST /identity/protected/auth/logout", "POST /identity/protected/auth/logout-all", "DELETE /identity/protected/auth/sessions/{sessionId}"} {
		if err := policy.Authorize(ctx, path); err != nil {
			t.Fatal("cleanup denied", err)
		}
		if err := policy.Authorize(context.Background(), path); err == nil {
			t.Fatal("anonymous cleanup accepted")
		}
	}
	if calls != before {
		t.Fatal("cleanup depends on registry")
	}
}

func testTenantLookup(tenant string) schoolgateway.TenantStateLookup {
	return func(_ context.Context, id string) (schoolgateway.TenantState, error) {
		if id != tenant {
			return schoolgateway.TenantState{}, schoolgateway.ErrTenantDenied
		}
		return schoolgateway.TenantState{ProjectID: "project-a", Active: true, Generation: 2}, nil
	}
}

func verifiedActor(actor schoolgateway.Principal) context.Context {
	actor.ProjectID = "project-a"
	if actor.SessionGeneration == 0 {
		actor.SessionGeneration = 2
	}
	ctx, err := scope.WithVerifiedExecution(schoolgateway.WithPrincipal(context.Background(), actor), scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: actor.ProjectID, TenantID: actor.TenantID},
		Capability: "identity.test", CallerProjectID: actor.ProjectID,
		PrincipalType: scope.User, PrincipalID: actor.AccountID, SessionID: actor.SessionID, WorkloadID: "workload",
	})
	if err != nil {
		panic(err)
	}
	return ctx
}
