package integration_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/client/mail"
)

func TestRegistryReconciliation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*http.Request, *grantVerifier)
		deny   bool
	}{
		{"valid", nil, false},
		{"revoked", func(_ *http.Request, g *grantVerifier) { g.deny = true }, true},
		{"project caller", func(_ *http.Request, g *grantVerifier) { g.caller = "11111111-1111-4111-8111-111111111111" }, true},
		{"missing token", func(r *http.Request, _ *grantVerifier) { r.Header.Del("Authorization") }, true},
		{"proof", func(r *http.Request, _ *grantVerifier) { r.Header.Set("X-GH-Identity-Proof", "secret") }, true},
		{"cookie", func(r *http.Request, _ *grantVerifier) { r.Header.Set("Cookie", "session=secret") }, true},
		{"project selector", func(r *http.Request, _ *grantVerifier) { r.Header.Set(integration.ProjectHeader, "project") }, true},
		{"query", func(r *http.Request, _ *grantVerifier) { r.URL.RawQuery = "tenant=x" }, true},
		{"empty query", func(r *http.Request, _ *grantVerifier) { r.URL.ForceQuery = true }, true},
		{"wrong method", func(r *http.Request, _ *grantVerifier) { r.Method = "GET" }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, mail.ReconciliationPath, nil)
			r.Pattern = "POST " + mail.ReconciliationPath
			r.Header.Set("Authorization", "Bearer token")
			g := &grantVerifier{}
			next := &nextVerifier{}
			if tc.change != nil {
				tc.change(r, g)
			}
			ctx, err := integration.WithRegistry(g, nil, next).VerifyWorkload(r.Context(), r)
			if (err != nil) != tc.deny || next.calls != 0 {
				t.Fatal("incorrect authorization or fallback", err)
			}
			if !tc.deny {
				execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, mail.ReconciliationScope)
				if err != nil || execution.PrincipalType != scope.Workload || execution.CallerProjectID != "" ||
					g.request.RequireDelegation || g.request.AllowInactiveTarget || g.request.Method != "POST" ||
					g.request.RequestURI != mail.ReconciliationPath {
					t.Fatal("incorrect execution", err)
				}
			}
		})
	}
}
