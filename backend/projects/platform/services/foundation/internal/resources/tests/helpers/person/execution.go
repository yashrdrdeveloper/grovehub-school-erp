package person

import (
	"context"

	"grovehub/libs/platform/scope"
)

// Execution returns an explicitly scoped test context for person mutations.
func Execution(ctx context.Context) context.Context {
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: "11111111-1111-4111-8111-111111111111", TenantID: "test-tenant"},
		Capability: "foundation.person.test", PrincipalType: scope.System, PrincipalID: "test-system",
	})
	if err != nil {
		panic(err)
	}
	return verified
}
