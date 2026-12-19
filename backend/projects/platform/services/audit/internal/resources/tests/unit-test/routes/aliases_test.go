package routes_test

import (
	"context"
	"net/http"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/audit/internal/app/routes"
)

func TestAuditDelegatedAliasDisablesBrowserCSRFOnlyInternally(t *testing.T) {
	registered := platformbootstrap.Routes{{
		Service: "audit", Method: http.MethodPost, Pattern: "/audit/protected/search",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Policy:    platformbootstrap.RoutePolicy{Capability: "audit.search", TargetScope: "TENANT", RequireActor: true, RequireAuthorization: true, RequireCSRF: true},
		RateLimit: 7, RateLimitKey: "POST /audit/protected/search",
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
	if alias.Pattern != "/audit/restricted/search" || alias.Access != platformbootstrap.Restricted || alias.Exposure != platformbootstrap.Internal ||
		!alias.Policy.RequireWorkload || !alias.Policy.RequireActor || alias.Policy.RequireAuthorization || alias.Policy.RequireCSRF || alias.WorkloadVerifier == nil ||
		alias.RateLimitKey != registered[0].RateLimitKey {
		t.Fatalf("Audit alias policy mismatch: %+v", alias)
	}
	if !registered[0].Policy.RequireAuthorization || !registered[0].Policy.RequireCSRF {
		t.Fatal("canonical browser route policy was modified")
	}
}
