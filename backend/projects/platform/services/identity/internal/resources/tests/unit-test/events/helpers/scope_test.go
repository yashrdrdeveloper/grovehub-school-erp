package helpers_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/events/helpers"
)

func TestTenantProject(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "tenant-a"
	ctx := context.Background()
	for _, candidate := range []context.Context{nil, ctx} {
		if _, err := helpers.TenantProject(candidate, tenant); !errors.Is(err, scope.ErrDenied) {
			t.Fatal(err)
		}
	}
	for _, target := range []scope.Target{
		{Level: scope.Platform},
		{Level: scope.Project, ProjectID: project},
		{Level: scope.Tenant, ProjectID: "invalid", TenantID: tenant},
		{Level: scope.Tenant, ProjectID: project, TenantID: "tenant-b"},
		{Level: scope.Tenant, ProjectID: project, TenantID: tenant},
	} {
		verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
			Target: target, Capability: "identity.test", PrincipalType: scope.Workload,
			PrincipalID: "worker", WorkloadID: "worker", CallerProjectID: "different-project",
		})
		if err != nil {
			t.Fatal(err)
		}
		got, err := helpers.TenantProject(verified, tenant)
		if target.Level == scope.Tenant && target.ProjectID == project && target.TenantID == tenant {
			if got != project || err != nil {
				t.Fatalf("incorrect resource project: %q, %v", got, err)
			}
		} else if got != "" || !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("wrong target accepted: %q, %v", got, err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := helpers.TenantProject(cancelled, tenant); !errors.Is(err, scope.ErrDenied) {
		t.Fatal(err)
	}
}
