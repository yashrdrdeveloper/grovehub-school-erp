package authorization_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

type verifyFunc func(context.Context, authorization.Request) (context.Context, error)

func (f verifyFunc) Verify(ctx context.Context, input authorization.Request) (context.Context, error) {
	return f(ctx, input)
}

func verifiedWorkload(ctx context.Context, input authorization.Request) (context.Context, error) {
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: input.Target, Capability: input.Capability,
		PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
	})
}

func TestProviderPolicyBindsMatchedRoute(t *testing.T) {
	const capability = "example.resource.read"
	target := scope.Target{Level: scope.Tenant, ProjectID: "project-a", TenantID: "tenant-b"}
	var calls int
	verifier := verifyFunc(func(ctx context.Context, input authorization.Request) (context.Context, error) {
		calls++
		if input.Target != target || input.Capability != capability ||
			input.Method != http.MethodGet || input.RequestURI != "/example/restricted/projects/project-a/tenants/tenant-b/resources?limit=1" ||
			input.Token != "signed-token" || input.AllowInactiveTarget {
			t.Fatalf("unexpected verification request: %+v", input)
		}
		return verifiedWorkload(ctx, input)
	})
	mux := http.NewServeMux()
	mux.Handle("GET /example/restricted/projects/{projectId}/tenants/{tenantId}/resources",
		authorization.Protect(verifier, authorization.RoutePolicy{
			Capability: capability, Level: scope.Tenant,
			ProjectParam: "projectId", TenantParam: "tenantId",
		}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := scope.Require(r.Context(), target, capability); err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(http.StatusNoContent)
		})))
	r := httptest.NewRequest(http.MethodGet, "/example/restricted/projects/project-a/tenants/tenant-b/resources?limit=1", nil)
	r.Header.Set("Authorization", "Bearer signed-token")
	r.Header.Set("X-Project-ID", "forged")
	r.Header.Set("X-Tenant-ID", "forged")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != http.StatusNoContent || calls != 1 {
		t.Fatalf("unexpected response %d or verifier calls %d", w.Code, calls)
	}
}

func TestProviderPolicyRejectsInvalidBindings(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/example/restricted/resources", nil)
	r.SetPathValue("projectId", "project-a")
	r.SetPathValue("tenantId", "tenant-b")

	for _, p := range []authorization.RoutePolicy{
		{},
		{Capability: "read", Level: scope.Platform, ProjectParam: "projectId"},
		{Capability: "read", Level: scope.Platform, AllowInactiveTarget: true},
		{Capability: "read", Level: scope.Project},
		{Capability: "read", Level: scope.Project, ProjectParam: "projectId", FixedProjectID: "fixed"},
		{Capability: "read", Level: scope.Project, ProjectParam: "missing"},
		{Capability: "read", Level: scope.Project, FixedProjectID: "fixed", TenantParam: "tenantId"},
		{Capability: "read", Level: scope.Tenant, ProjectParam: "projectId"},
		{Capability: "read", Level: scope.Tenant, ProjectParam: "projectId", TenantParam: "projectId"},
		{Capability: "read", Level: scope.Tenant, FixedProjectID: "fixed", TenantParam: "missing"},
		{Capability: " read", Level: scope.Platform},
	} {
		if _, err := p.Resolve(r); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("invalid policy accepted: %+v", p)
		}
	}
	for _, tc := range []struct {
		policy authorization.RoutePolicy
		target scope.Target
	}{
		{authorization.RoutePolicy{Capability: "read", Level: scope.Platform}, scope.Target{Level: scope.Platform}},
		{authorization.RoutePolicy{Capability: "read", Level: scope.Project, ProjectParam: "projectId"}, scope.Target{Level: scope.Project, ProjectID: "project-a"}},
		{authorization.RoutePolicy{Capability: "read", Level: scope.Tenant, FixedProjectID: "fixed", TenantParam: "tenantId"}, scope.Target{Level: scope.Tenant, ProjectID: "fixed", TenantID: "tenant-b"}},
	} {
		got, err := tc.policy.Resolve(r)
		if err != nil || got.Target != tc.target {
			t.Fatalf("unexpected target: %+v, %v", got, err)
		}
	}
}

func TestProviderAuthorizationFailsClosed(t *testing.T) {
	policy := authorization.HTTPPolicy{Capability: "read", Target: scope.Target{Level: scope.Platform}}
	for _, header := range []string{"Cookie", "X-GH-Identity-Proof"} {
		r := httptest.NewRequest(http.MethodGet, "/example/restricted/resources", nil)
		r.Header.Set("Authorization", "Bearer token")
		r.Header.Set(header, "untrusted")
		_, err := authorization.AuthorizeHTTP(r.Context(), r, verifyFunc(func(context.Context, authorization.Request) (context.Context, error) {
			t.Fatal("browser credentials reached verifier")
			return nil, nil
		}), policy)
		if !errors.Is(err, scope.ErrDenied) {
			t.Fatal("browser credentials accepted")
		}
	}

	r := httptest.NewRequest(http.MethodGet, "/example/restricted/resources", nil)
	r.Header.Set("Authorization", "Bearer token")
	for _, verifier := range []authorization.Verifier{
		nil,
		verifyFunc(func(context.Context, authorization.Request) (context.Context, error) {
			return nil, nil
		}),
		verifyFunc(func(context.Context, authorization.Request) (context.Context, error) {
			return nil, errors.New("registry unavailable")
		}),
		verifyFunc(func(ctx context.Context, input authorization.Request) (context.Context, error) {
			input.Capability = "different"
			return verifiedWorkload(ctx, input)
		}),
		verifyFunc(func(ctx context.Context, input authorization.Request) (context.Context, error) {
			return scope.WithVerifiedExecution(ctx, scope.Execution{
				Target: input.Target, Capability: input.Capability,
				PrincipalType: scope.System, PrincipalID: "system",
			})
		}),
	} {
		if _, err := authorization.AuthorizeHTTP(r.Context(), r, verifier, policy); !errors.Is(err, scope.ErrDenied) {
			t.Fatal("invalid verifier result accepted")
		}
	}
}

func TestProtectDoesNotUsePreexistingExecution(t *testing.T) {
	target := scope.Target{Level: scope.Platform}
	ctx, err := verifiedWorkload(context.Background(), authorization.Request{Target: target, Capability: "read"})
	if err != nil {
		t.Fatal(err)
	}
	handler := authorization.Protect(verifyFunc(func(context.Context, authorization.Request) (context.Context, error) {
		return nil, scope.ErrDenied
	}), authorization.RoutePolicy{Level: scope.Platform, Capability: "read"}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("unauthorized handler reached")
	}))
	r := httptest.NewRequest(http.MethodGet, "/example/restricted/resources", nil).WithContext(ctx)
	r.Pattern = "GET /example/restricted/resources"
	r.Header.Set("Authorization", "Bearer rejected")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("request did not fail closed")
	}
}

func TestProtectRequiresRestrictedRegisteredMethod(t *testing.T) {
	verifier := verifyFunc(func(context.Context, authorization.Request) (context.Context, error) {
		t.Fatal("invalid route reached verifier")
		return nil, nil
	})
	handler := authorization.Protect(verifier, authorization.RoutePolicy{
		Level: scope.Platform, Capability: "read",
	}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("invalid route reached handler")
	}))
	for _, pattern := range []string{"", "HEAD /example/public/resources", "HEAD /example/protected/resources", "GET /example/restricted/resources"} {
		r := httptest.NewRequest(http.MethodHead, "/example/restricted/resources", nil)
		r.Pattern = pattern
		r.Header.Set("Authorization", "Bearer token")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("invalid registration accepted: %q", pattern)
		}
	}
}
