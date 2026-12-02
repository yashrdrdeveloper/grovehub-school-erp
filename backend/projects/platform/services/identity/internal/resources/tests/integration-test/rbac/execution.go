package rbac_test

import (
	"context"

	. "github.com/onsi/gomega"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

const testProjectID = "10000000-0000-4000-8000-000000000010"

func scopedPrincipal(ctx context.Context, principal session.Principal) context.Context {
	principal.ProjectID = testProjectID
	ctx = session.WithPrincipal(ctx, principal)
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: testProjectID, TenantID: principal.TenantID},
		Capability: "identity.test", CallerProjectID: testProjectID,
		PrincipalType: scope.User, PrincipalID: principal.AccountID,
		WorkloadID: "test-workload", SessionID: principal.SessionID,
	})
	Expect(err).NotTo(HaveOccurred())
	return verified
}

// Explicit synthetic scope for isolated test operations without a live Registry.
// Session generation and credential validity are tested independently.
func scopedSystem(ctx context.Context, tenantID string) context.Context {
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: testProjectID, TenantID: tenantID},
		Capability: "identity.test", PrincipalType: scope.System, PrincipalID: "test-system",
	})
	Expect(err).NotTo(HaveOccurred())
	return verified
}

func testTenantLookup(tenant string) session.TenantStateLookup {
	return func(_ context.Context, id string) (session.TenantState, error) {
		if id != tenant {
			return session.TenantState{}, session.ErrTenantDenied
		}
		return session.TenantState{ProjectID: testProjectID, Generation: 1, Active: true}, nil
	}
}
