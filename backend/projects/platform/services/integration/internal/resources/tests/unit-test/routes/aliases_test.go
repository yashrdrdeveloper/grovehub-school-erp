package routes_test

import (
	"context"
	"net/http"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/integration/internal/app/routes"
)

func TestIntegrationAliasUsesWorkloadPolicyWithoutBrowserCSRF(t *testing.T) {
	registered := platformbootstrap.Routes{{
		Service: "integration", Method: http.MethodPost, Pattern: "/integrations/protected/connections/{id}/test",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Policy:    platformbootstrap.RoutePolicy{Capability: "integration.test", TargetScope: "TENANT", RequireActor: true, RequireCSRF: true},
		RateLimit: 5, RateLimitKey: "POST /integrations/protected/connections/{id}/test",
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	}}
	verify := func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	got := routes.WithAliases(registered, verify)
	if len(got) != 2 {
		t.Fatalf("route count=%d, want 2", len(got))
	}
	alias := got[1]
	if alias.Pattern != "/integrations/restricted/connections/{id}/test" || alias.Access != platformbootstrap.Restricted || alias.Exposure != platformbootstrap.Internal ||
		!alias.Policy.RequireWorkload || !alias.Policy.RequireActor || alias.Policy.RequireAuthorization || alias.Policy.RequireCSRF || alias.WorkloadVerifier == nil ||
		alias.RateLimitKey != registered[0].RateLimitKey {
		t.Fatalf("integration alias policy mismatch: %+v", alias)
	}
}
