package gateway_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
	"grovehub/libs/platform/session"
)

type sessionVerifier struct {
	principal session.Principal
	err       error
}

func (v sessionVerifier) VerifyAccess(context.Context, string) (session.Principal, error) {
	return v.principal, v.err
}

type routeAuthorizer struct{ err error }

func (a routeAuthorizer) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	if _, ok := session.PrincipalFrom(ctx); !ok {
		return errors.New("verified actor missing")
	}
	if pattern != "POST /audit/protected/search" {
		return errors.New("unexpected protected route")
	}
	return a.err
}

func TestProtectedRouteRequiresActorCSRFAndAuthorization(t *testing.T) {
	called := 0
	route := platformbootstrap.Route{
		Service: "audit", Method: http.MethodPost, Pattern: "/audit/protected/search",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Policy: platformbootstrap.RoutePolicy{Capability: "audit.search", TargetScope: "TENANT", RequireActor: true, RequireCSRF: true, RequireAuthorization: true},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := session.PrincipalFrom(r.Context())
			if !ok || principal.TenantID != "tenant-a" {
				t.Error("handler did not receive verified tenant actor")
			}
			called++
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	config := platformgateway.Config{
		Routes:    platformbootstrap.Routes{route},
		Sessions:  sessionVerifier{principal: session.Principal{AccountID: "account-a", ProjectID: "project-a", TenantID: "tenant-a", SessionID: "session-a", SessionGeneration: 1}},
		Authorize: routeAuthorizer{}, Origin: "https://school.example",
	}
	gateway, err := platformgateway.New(config)
	if err != nil {
		t.Fatal(err)
	}
	request := func(withActor, withCSRF bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, route.Pattern, nil)
		r.Header.Set("Origin", config.Origin)
		if withActor {
			r.AddCookie(&http.Cookie{Name: session.AccessCookie, Value: "access"})
		}
		if withCSRF {
			r.AddCookie(&http.Cookie{Name: session.CSRFName, Value: "csrf-token"})
			r.Header.Set("X-CSRF-Token", "csrf-token")
		}
		return r
	}
	for _, test := range []struct {
		name        string
		actor, csrf bool
		status      int
	}{
		{name: "missing actor", csrf: true, status: http.StatusUnauthorized},
		{name: "missing CSRF", actor: true, status: http.StatusForbidden},
		{name: "valid actor and CSRF", actor: true, csrf: true, status: http.StatusNoContent},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			gateway.ServeHTTP(response, request(test.actor, test.csrf))
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
	if called != 1 {
		t.Fatalf("protected handler calls = %d, want 1", called)
	}
}

func TestRestrictedRouteFailsClosedOnMissingWorkloadAndIsNotExternal(t *testing.T) {
	called := 0
	route := platformbootstrap.Route{
		Service: "audit", Method: http.MethodPost, Pattern: "/audit/restricted/projects/{projectId}/activities",
		Access: platformbootstrap.Restricted, Exposure: platformbootstrap.Internal,
		Policy: platformbootstrap.RoutePolicy{Capability: "audit.project-activity.write", TargetScope: "PROJECT", TargetProjectSource: "projectId", RequireWorkload: true},
		WorkloadVerifier: func(ctx context.Context, request *http.Request, policy platformbootstrap.RoutePolicy) (context.Context, error) {
			if policy.Capability != "audit.project-activity.write" || policy.TargetScope != "PROJECT" {
				return nil, errors.New("unexpected workload policy")
			}
			if request.Header.Get("X-Test-Workload") != "valid" {
				return nil, errors.New("workload authentication failed")
			}
			return context.WithValue(ctx, workloadKey{}, "verified"), nil
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			called++
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
	if err != nil {
		t.Fatal(err)
	}
	unauthenticated := httptest.NewRecorder()
	gateway.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodPost, "/audit/restricted/projects/project-a/activities", nil))
	if unauthenticated.Code != http.StatusForbidden || called != 0 {
		t.Fatalf("unauthenticated workload status/calls = %d/%d", unauthenticated.Code, called)
	}

	external := httptest.NewRecorder()
	gateway.External().ServeHTTP(external, httptest.NewRequest(http.MethodPost, "/audit/restricted/projects/project-a/activities", nil))
	if external.Code != http.StatusNotFound {
		t.Fatalf("internal route exposed externally with status %d", external.Code)
	}

	verified := httptest.NewRequest(http.MethodPost, "/audit/restricted/projects/project-a/activities", nil)
	verified.Header.Set("X-Test-Workload", "valid")
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, verified)
	if response.Code != http.StatusNoContent || called != 1 {
		t.Fatalf("verified workload status/calls = %d/%d", response.Code, called)
	}
}

func TestGatewayRequiresAuthenticationDependenciesAtConstruction(t *testing.T) {
	route := platformbootstrap.Route{
		Service: "identity", Method: http.MethodGet, Pattern: "/identity/protected/profile",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	}
	if _, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}}); err == nil {
		t.Fatal("protected Gateway without a session verifier was accepted")
	}
	var nilVerifier *sessionVerifier
	if _, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}, Sessions: nilVerifier}); err == nil {
		t.Fatal("protected Gateway with a typed-nil session verifier was accepted")
	}
}

func TestProtectedRouteCanDelegateSessionVerificationWithoutCreatingPrincipal(t *testing.T) {
	verified := 0
	route := platformbootstrap.Route{
		Service: "school-identity", Method: http.MethodGet, Pattern: "/identity/protected/auth/me",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		ExternalSessionVerifier: func(_ context.Context, proof string) error {
			if proof != "opaque-platform-proof" {
				return errors.New("unexpected proof")
			}
			verified++
			return nil
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, exists := session.PrincipalFrom(r.Context()); exists {
				t.Error("external verifier fabricated a local session principal")
			}
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	gateway, err := platformgateway.New(platformgateway.Config{
		Routes: platformbootstrap.Routes{route}, Origin: "https://school.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, route.Pattern, nil)
	request.AddCookie(&http.Cookie{Name: session.AccessCookie, Value: "opaque-platform-proof"})
	request.Header.Set("Origin", "https://school.example")
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || verified != 1 {
		t.Fatalf("status/verifications=%d/%d", response.Code, verified)
	}

	missing := httptest.NewRecorder()
	gateway.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
	if missing.Code != http.StatusUnauthorized || verified != 1 {
		t.Fatalf("missing-proof status/verifications=%d/%d", missing.Code, verified)
	}
}

func TestIdentityProofFailureAlwaysRejectsWithoutExecutingHandler(t *testing.T) {
	newRoute := func(adapter func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool) platformbootstrap.Route {
		return platformbootstrap.Route{
			Service: "identity", Method: http.MethodGet, Pattern: "/identity/public/proof/check",
			Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Policy:               platformbootstrap.RoutePolicy{RequireIdentityProof: true, IdentityProofTarget: "BEARER:Recovery"},
			IdentityProofAdapter: adapter,
			Handler:              http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		}
	}
	t.Run("missing adapter rejected during construction", func(t *testing.T) {
		if _, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{newRoute(nil)}}); err == nil {
			t.Fatal("proof route without adapter was accepted")
		}
	})
	t.Run("false without response writes rejection", func(t *testing.T) {
		calls := 0
		route := newRoute(func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool {
			return false
		})
		route.Handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ })
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
		if response.Code != http.StatusForbidden || calls != 0 {
			t.Fatalf("status/calls=%d/%d", response.Code, calls)
		}
	})
	t.Run("false after response preserves rejection", func(t *testing.T) {
		route := newRoute(func(w http.ResponseWriter, _ *http.Request, _ platformbootstrap.RoutePolicy, _ context.Context) bool {
			http.Error(w, "proof denied", http.StatusUnauthorized)
			return false
		})
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
		if response.Code != http.StatusUnauthorized || response.Body.String() != "proof denied\n" {
			t.Fatalf("response was overwritten: %d %q", response.Code, response.Body.String())
		}
	})
	t.Run("false after success response converts to rejection", func(t *testing.T) {
		route := newRoute(func(w http.ResponseWriter, _ *http.Request, _ platformbootstrap.RoutePolicy, _ context.Context) bool {
			w.WriteHeader(http.StatusNoContent)
			return false
		})
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
		if response.Code != http.StatusForbidden {
			t.Fatalf("failed adapter retained a successful status: %d", response.Code)
		}
	})
	t.Run("success after writing rejection cannot execute controller", func(t *testing.T) {
		calls := 0
		route := newRoute(func(w http.ResponseWriter, _ *http.Request, _ platformbootstrap.RoutePolicy, _ context.Context) bool {
			http.Error(w, "proof denied", http.StatusForbidden)
			return true
		})
		route.Handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ })
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
		if response.Code != http.StatusForbidden || calls != 0 {
			t.Fatalf("status/calls=%d/%d", response.Code, calls)
		}
	})
	t.Run("canceled request is rejected before adapter", func(t *testing.T) {
		called := false
		route := newRoute(func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool {
			called = true
			return true
		})
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil).WithContext(ctx))
		if response.Code != http.StatusForbidden || called {
			t.Fatalf("status/adapter-called=%d/%t", response.Code, called)
		}
	})
	t.Run("successful adaptation invokes controller", func(t *testing.T) {
		calls := 0
		route := newRoute(func(http.ResponseWriter, *http.Request, platformbootstrap.RoutePolicy, context.Context) bool {
			return true
		})
		route.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) })
		gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, route.Pattern, nil))
		if response.Code != http.StatusNoContent || calls != 1 {
			t.Fatalf("status/calls=%d/%d", response.Code, calls)
		}
	})
}

func TestOriginValidationRejectsMalformedAndAllowsConfiguredLoopbackDevelopment(t *testing.T) {
	route := platformbootstrap.Route{
		Service: "public", Method: http.MethodPost, Pattern: "/public/mutate", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
	}
	if _, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}, Origin: "https://school.example/path"}); err == nil {
		t.Fatal("Gateway accepted a configured Origin containing a path")
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}, Origin: "http://localhost:8080"})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		origin string
		status int
	}{
		{origin: "http://127.0.0.1:8080", status: http.StatusNoContent},
		{origin: "http://attacker.example:8080", status: http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodPost, route.Pattern, nil)
		request.Header.Set("Origin", test.origin)
		response := httptest.NewRecorder()
		gateway.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("Origin %q status=%d, want %d", test.origin, response.Code, test.status)
		}
	}
}

func TestProtectedAuthenticationRejectsDuplicateCookiesAndInvalidPrincipals(t *testing.T) {
	route := platformbootstrap.Route{
		Service: "identity", Method: http.MethodGet, Pattern: "/identity/protected/profile",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
	}
	for _, test := range []struct {
		name     string
		verifier session.AccessVerifier
		cookies  []string
	}{
		{name: "invalid principal", verifier: sessionVerifier{principal: session.Principal{AccountID: "account"}}, cookies: []string{"access"}},
		{name: "duplicate cookie", verifier: sessionVerifier{principal: session.Principal{AccountID: "account", SessionID: "session", SessionGeneration: 1}}, cookies: []string{"access", "other"}},
		{name: "revoked session", verifier: sessionVerifier{err: errors.New("revoked")}, cookies: []string{"access"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			gateway, err := platformgateway.New(platformgateway.Config{Routes: platformbootstrap.Routes{route}, Sessions: test.verifier})
			if err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodGet, route.Pattern, nil)
			for _, cookie := range test.cookies {
				request.AddCookie(&http.Cookie{Name: session.AccessCookie, Value: cookie})
			}
			response := httptest.NewRecorder()
			gateway.ServeHTTP(response, request)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d, want 401", response.Code)
			}
		})
	}
}

func TestOriginAndCSRFRejectAmbiguousValues(t *testing.T) {
	route := platformbootstrap.Route{
		Service: "browser", Method: http.MethodPost, Pattern: "/browser/protected/mutate",
		Access: platformbootstrap.Protected, Exposure: platformbootstrap.External,
		Policy:  platformbootstrap.RoutePolicy{RequireCSRF: true},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
	}
	gateway, err := platformgateway.New(platformgateway.Config{
		Routes: platformbootstrap.Routes{route}, Sessions: sessionVerifier{principal: session.Principal{AccountID: "account", SessionID: "session", SessionGeneration: 1}},
		Origin: "https://school.example",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, route.Pattern, nil)
		r.Header.Set("Origin", "https://school.example")
		r.AddCookie(&http.Cookie{Name: session.AccessCookie, Value: "access"})
		r.AddCookie(&http.Cookie{Name: session.CSRFName, Value: "csrf"})
		r.Header.Set("X-CSRF-Token", "csrf")
		return r
	}
	duplicateOrigin := request()
	duplicateOrigin.Header.Add("Origin", "https://school.example")
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, duplicateOrigin)
	if response.Code != http.StatusForbidden {
		t.Fatalf("duplicate Origin status=%d", response.Code)
	}
	duplicateCSRF := request()
	duplicateCSRF.Header.Add("X-CSRF-Token", "csrf")
	response = httptest.NewRecorder()
	gateway.ServeHTTP(response, duplicateCSRF)
	if response.Code != http.StatusForbidden {
		t.Fatalf("duplicate CSRF header status=%d", response.Code)
	}
	duplicateCookie := request()
	duplicateCookie.AddCookie(&http.Cookie{Name: session.CSRFName, Value: "csrf"})
	response = httptest.NewRecorder()
	gateway.ServeHTTP(response, duplicateCookie)
	if response.Code != http.StatusForbidden {
		t.Fatalf("duplicate CSRF cookie status=%d", response.Code)
	}
}

func TestGatewayPreservesServeMuxMethodPathAndEncodingSemantics(t *testing.T) {
	var calls []string
	routes := platformbootstrap.Routes{
		{Service: "catalog", Method: http.MethodGet, Pattern: "/items/{id}", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, "wildcard:"+r.PathValue("id")+":"+r.Pattern)
				w.WriteHeader(http.StatusNoContent)
			})},
		{Service: "catalog", Method: http.MethodGet, Pattern: "/items/fixed", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls = append(calls, "static")
				w.WriteHeader(http.StatusNoContent)
			})},
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		method, path, want string
	}{
		{http.MethodGet, "/items/fixed", "static"},
		{http.MethodGet, "/items/a%2Fb", "wildcard:a/b:GET /items/{id}"},
		{http.MethodHead, "/items/head", "wildcard:head:GET /items/{id}"},
	} {
		response := httptest.NewRecorder()
		gateway.External().ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
		if response.Code != http.StatusNoContent || calls[len(calls)-1] != test.want {
			t.Fatalf("%s %s: status=%d last call=%q, want %q", test.method, test.path, response.Code, calls[len(calls)-1], test.want)
		}
	}
}

func TestGatewayDoesNotUseDifferentExposurePolicyForWrongMethod(t *testing.T) {
	var externalCalls, internalCalls int
	routes := platformbootstrap.Routes{
		{Service: "external", Method: http.MethodGet, Pattern: "/same", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { externalCalls++ })},
		{Service: "internal", Method: http.MethodPost, Pattern: "/same", Access: platformbootstrap.Restricted, Exposure: platformbootstrap.Internal,
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { internalCalls++ })},
	}
	// The internal contract requires a service-owned workload verifier.
	routes[1].Policy = platformbootstrap.RoutePolicy{Capability: "test.write", TargetScope: "PLATFORM", RequireWorkload: true}
	routes[1].WorkloadVerifier = func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	wrongMethod := httptest.NewRecorder()
	gateway.ServeHTTP(wrongMethod, httptest.NewRequest(http.MethodPatch, "/same", nil))
	if wrongMethod.Code != http.StatusMethodNotAllowed || externalCalls != 0 || internalCalls != 0 {
		t.Fatalf("wrong-method dispatch: status=%d external=%d internal=%d", wrongMethod.Code, externalCalls, internalCalls)
	}
	gateway.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/same", nil))
	if externalCalls != 1 || internalCalls != 0 {
		t.Fatalf("GET dispatch: external=%d internal=%d", externalCalls, internalCalls)
	}
}

func TestCombinedDispatchPreservesServeMuxSpecificityAcrossExposure(t *testing.T) {
	externalCalls, internalCalls := 0, 0
	routes := platformbootstrap.Routes{
		{Service: "external", Method: http.MethodGet, Pattern: "/items/fixed", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { externalCalls++ })},
		{Service: "internal", Method: http.MethodGet, Pattern: "/items/{id}", Access: platformbootstrap.Restricted, Exposure: platformbootstrap.Internal,
			Policy: platformbootstrap.RoutePolicy{Capability: "test.read", TargetScope: "PLATFORM", RequireWorkload: true},
			WorkloadVerifier: func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
				return ctx, nil
			},
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { internalCalls++ })},
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/items/fixed", nil))
	if response.Code != http.StatusOK || externalCalls != 1 || internalCalls != 0 {
		t.Fatalf("most-specific public route dispatch: status=%d external=%d internal=%d", response.Code, externalCalls, internalCalls)
	}
	response = httptest.NewRecorder()
	gateway.External().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/items/other", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("external mux exposed internal wildcard with status %d", response.Code)
	}
}

func TestGatewayRateLimitsByHostAndUsesIndependentInstances(t *testing.T) {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	route := platformbootstrap.Route{
		Service: "public", Method: http.MethodGet, Pattern: "/limited", Access: platformbootstrap.Public,
		Exposure: platformbootstrap.External, RateLimit: 2,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }),
	}
	config := platformgateway.Config{Routes: platformbootstrap.Routes{route}, Clock: func() time.Time { return clock }}
	first, err := platformgateway.New(config)
	if err != nil {
		t.Fatal(err)
	}
	second, err := platformgateway.New(config)
	if err != nil {
		t.Fatal(err)
	}
	request := func(remote string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/limited", nil)
		r.RemoteAddr = remote
		return r
	}
	firstRequest := httptest.NewRecorder()
	first.ServeHTTP(firstRequest, request("192.0.2.1:40001"))
	if firstRequest.Code != http.StatusNoContent {
		t.Fatalf("first request status = %d", firstRequest.Code)
	}
	clock = clock.Add(30 * time.Second)
	secondRequest := httptest.NewRecorder()
	first.ServeHTTP(secondRequest, request("192.0.2.1:50122"))
	if secondRequest.Code != http.StatusNoContent {
		t.Fatalf("same host with a new source port was denied: %d", secondRequest.Code)
	}
	clock = clock.Add(10 * time.Second)
	blocked := httptest.NewRecorder()
	first.ServeHTTP(blocked, request("192.0.2.1:44444"))
	if blocked.Code != http.StatusTooManyRequests || blocked.Header().Get("Retry-After") != "20" {
		t.Fatalf("limit response status/retry-after = %d/%q", blocked.Code, blocked.Header().Get("Retry-After"))
	}
	independent := httptest.NewRecorder()
	second.ServeHTTP(independent, request("192.0.2.1:44444"))
	if independent.Code != http.StatusNoContent {
		t.Fatalf("separate Gateway instance shared rate-limit state: %d", independent.Code)
	}
}

func TestGatewayAliasesShareTheirCanonicalRateLimitKey(t *testing.T) {
	canonicalCalls, aliasCalls := 0, 0
	key := "POST /identity/public/auth/login"
	routes := platformbootstrap.Routes{
		{Service: "identity", Method: http.MethodPost, Pattern: "/identity/public/auth/login", Access: platformbootstrap.Public, Exposure: platformbootstrap.External,
			RateLimit: 1, RateLimitKey: key, Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { canonicalCalls++ })},
		{Service: "identity", Method: http.MethodPost, Pattern: "/identity/restricted/auth/login", Access: platformbootstrap.Restricted, Exposure: platformbootstrap.Internal,
			Policy:    platformbootstrap.RoutePolicy{Capability: "identity.auth.login", TargetScope: "PROJECT", RequireWorkload: true},
			RateLimit: 1, RateLimitKey: key,
			WorkloadVerifier: func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
				return ctx, nil
			},
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { aliasCalls++ })},
	}
	gateway, err := platformgateway.New(platformgateway.Config{Routes: routes, Origin: "https://school.example"})
	if err != nil {
		t.Fatal(err)
	}
	canonical := httptest.NewRequest(http.MethodPost, routes[0].Pattern, nil)
	canonical.Header.Set("Origin", "https://school.example")
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, canonical)
	if response.Code != http.StatusOK || canonicalCalls != 1 {
		t.Fatalf("canonical route status/calls=%d/%d", response.Code, canonicalCalls)
	}
	alias := httptest.NewRequest(http.MethodPost, routes[1].Pattern, nil)
	response = httptest.NewRecorder()
	gateway.ServeHTTP(response, alias)
	if response.Code != http.StatusTooManyRequests || aliasCalls != 0 {
		t.Fatalf("alias route bypassed shared quota: status/calls=%d/%d", response.Code, aliasCalls)
	}
}

type workloadKey struct{}
