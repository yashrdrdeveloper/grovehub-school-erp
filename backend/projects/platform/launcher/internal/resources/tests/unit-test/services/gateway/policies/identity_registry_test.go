package policies_test

import (
	"testing"

	"grovehub/launcher/internal/src/services/gateway/policies"
	"grovehub/libs/platform/scope"
)

func TestIdentityRegistryPolicy(t *testing.T) {
	for _, tc := range []struct {
		pattern    string
		capability string
		level      scope.Level
	}{
		{"POST /identity/restricted/auth/login", "identity.auth.login", scope.Project},
		{"POST /identity/restricted/auth/refresh", "identity.auth.refresh", scope.Project},
		{"POST /identity/restricted/accounts/setup", "identity.auth.setup", scope.Project},
		{"GET /identity/restricted/auth/me", "identity.auth.me", scope.Tenant},
		{"POST /identity/restricted/accounts", "identity.accounts.create", scope.Tenant},
		{"POST /identity/restricted/approvals/{requestId}/approve", "identity.approvals.approve", scope.Tenant},
		{"GET /identity/restricted/roles/{roleId}/permissions", "identity.roles.permissions", scope.Tenant},
	} {
		capability, level, ok := policies.IdentityRegistryPolicy(tc.pattern)
		if !ok || capability != tc.capability || level != tc.level {
			t.Fatalf("unexpected policy for %s: %s, %s, %v", tc.pattern, capability, level, ok)
		}
	}
	for _, pattern := range []string{
		"GET /identity/restricted/unknown",
		"GET /identity/public/auth/me",
		"GET /identity/restricted/accounts/actual-id",
		"HEAD /identity/restricted/auth/me",
		"GET /integrations/restricted/providers",
	} {
		if _, _, ok := policies.IdentityRegistryPolicy(pattern); ok {
			t.Fatalf("unregistered Identity policy accepted: %s", pattern)
		}
	}
}
