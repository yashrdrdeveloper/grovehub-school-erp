package gateway_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
	"grovehub/libs/platform/session"
)

type sessionVerifier struct{ principal session.Principal }

func (v sessionVerifier) VerifyAccess(context.Context, string) (session.Principal, error) {
	return v.principal, nil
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
		Sessions:  sessionVerifier{principal: session.Principal{AccountID: "account-a", ProjectID: "project-a", TenantID: "tenant-a", SessionID: "session-a"}},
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

type workloadKey struct{}
