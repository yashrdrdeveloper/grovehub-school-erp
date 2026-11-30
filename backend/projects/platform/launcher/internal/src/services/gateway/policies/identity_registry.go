package policies

import "grovehub/libs/platform/scope"

// IdentityRegistryPolicy describes the intended Registry grant level for an
// exact Identity route. It does not authenticate a request or grant access.
// Pre-session operations must be bound to the verified calling project;
// actor operations additionally require an independently verified tenant session.
func IdentityRegistryPolicy(pattern string) (capability string, level scope.Level, ok bool) {
	policy, found := identity[pattern]
	if !found {
		return "", "", false
	}
	if policy.RequireActor {
		return policy.Scope, scope.Tenant, true
	}
	return policy.Scope, scope.Project, true
}
