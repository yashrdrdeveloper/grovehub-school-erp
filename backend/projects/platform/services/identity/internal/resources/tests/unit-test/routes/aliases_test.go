package routes_test

import (
	"context"
	"net/http"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/identity/internal/app/routes"
)

func TestIdentityAliasesKeepWorkloadAndProofButUseInternalCSRFPolicy(t *testing.T) {
	registered := platformbootstrap.Routes{
		{Service: "identity", Method: http.MethodPost, Pattern: "/identity/public/auth/refresh", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Policy:    platformbootstrap.RoutePolicy{Capability: "identity.auth.refresh", TargetScope: "PROJECT", RequireWorkload: true, RequireIdentityProof: true, IdentityProofTarget: "COOKIE:Refresh", RequireCSRF: true},
			RateLimit: 30, RateLimitKey: "POST /identity/public/auth/refresh", Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})},
		{Service: "identity", Method: http.MethodPost, Pattern: "/identity/protected/accounts", Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
			Policy:  platformbootstrap.RoutePolicy{Capability: "identity.accounts.create", TargetScope: "TENANT", RequireActor: true, RequireAuthorization: true, RequireCSRF: true},
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})},
	}
	verify := func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	adapt := func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool {
		return true
	}
	got := routes.WithAliases(registered, verify, adapt)
	if len(got) != 4 {
		t.Fatalf("route count=%d, want 4", len(got))
	}
	refresh := got[2]
	if refresh.Pattern != "/identity/restricted/auth/refresh" || refresh.Access != platformbootstrap.Restricted || refresh.Exposure != platformbootstrap.Internal ||
		!refresh.Policy.RequireWorkload || !refresh.Policy.RequireIdentityProof || refresh.Policy.RequireCSRF || refresh.WorkloadVerifier == nil || refresh.IdentityProofAdapter == nil ||
		refresh.RateLimit != 30 || refresh.RateLimitKey != registered[0].RateLimitKey {
		t.Fatalf("refresh alias policy mismatch: %+v", refresh)
	}
	account := got[3]
	if account.Pattern != "/identity/restricted/accounts" || account.Policy.RequireAuthorization || !account.Policy.RequireActor || !account.Policy.RequireWorkload || account.Policy.RequireCSRF ||
		account.Policy.AuthorizationRoute != "POST /identity/protected/accounts" || account.WorkloadVerifier == nil {
		t.Fatalf("protected account alias policy mismatch: %+v", account)
	}
	if !registered[1].Policy.RequireAuthorization || !registered[1].Policy.RequireCSRF {
		t.Fatal("canonical browser policy was modified")
	}
}
