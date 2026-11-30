package integration_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
)

func TestRegistryIntegrationCatalog(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*http.Request, *grantVerifier)
		deny   bool
	}{
		{"valid", nil, false},
		{"revoked grant", func(_ *http.Request, v *grantVerifier) { v.deny = true }, true},
		{"missing credential", func(r *http.Request, _ *grantVerifier) { r.Header.Del("Authorization") }, true},
		{"browser proof", func(r *http.Request, _ *grantVerifier) { r.Header.Set("X-GH-Identity-Proof", "secret") }, true},
		{"browser cookie", func(r *http.Request, _ *grantVerifier) { r.Header.Set("Cookie", "session=secret") }, true},
		{"project selector", func(r *http.Request, _ *grantVerifier) { r.Header.Set(integration.ProjectHeader, "other") }, true},
		{"query", func(r *http.Request, _ *grantVerifier) { r.URL.RawQuery = "tenant=other" }, true},
		{"empty query", func(r *http.Request, _ *grantVerifier) { r.URL.ForceQuery = true }, true},
		{"encoded path", func(r *http.Request, _ *grantVerifier) { r.URL.RawPath = "/integrations/restricted/%70roviders" }, true},
		{"body", func(r *http.Request, _ *grantVerifier) {
			r.Body = http.NoBody
			r.ContentLength = 10
		}, true},
		{"body reader", func(r *http.Request, _ *grantVerifier) {
			r.Body = httptest.NewRequest("POST", "/", strings.NewReader("x")).Body
		}, true},
		{"wrong method", func(r *http.Request, _ *grantVerifier) { r.Method = http.MethodPost }, true},
		{"other route", func(r *http.Request, _ *grantVerifier) { r.Pattern = "GET /integrations/restricted/connections" }, true},
		{"other path", func(r *http.Request, _ *grantVerifier) { r.URL.Path += "/gmail" }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, integration.CatalogPath, nil)
			r.Pattern = integration.CatalogPattern
			r.Header.Set("Authorization", "Bearer token")
			v := &grantVerifier{caller: "internal-tool-project"}
			if tc.change != nil {
				tc.change(r, v)
			}
			ctx, err := integration.NewCatalog(v).VerifyWorkload(r.Context(), r)
			if tc.deny {
				if ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
					t.Fatalf("unexpected authorization: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			target := scope.Target{Level: scope.Platform}
			execution, err := scope.Require(ctx, target, integration.CatalogCapability)
			if err != nil || execution.PrincipalType != scope.Workload ||
				v.request.Target != target || v.request.Capability != integration.CatalogCapability ||
				v.request.RequireDelegation || v.request.AllowInactiveTarget ||
				v.request.Method != http.MethodGet || v.request.RequestURI != integration.CatalogPath {
				t.Fatalf("invalid catalog authorization: %+v, %+v, %v", execution, v.request, err)
			}
		})
	}
}

func TestRegistryIntegrationCatalogMissingDependency(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, integration.CatalogPath, nil)
	r.Pattern = integration.CatalogPattern
	r.Header.Set("Authorization", "Bearer token")
	ctx, err := integration.NewCatalog(nil).VerifyWorkload(context.Background(), r)
	if ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("missing verifier accepted")
	}
}
