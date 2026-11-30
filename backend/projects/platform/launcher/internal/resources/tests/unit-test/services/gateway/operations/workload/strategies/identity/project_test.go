package identity_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
)

const projectID = "11111111-1111-4111-8111-111111111111"

func projectRequest(method, path string, proof bool) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.Pattern = method + " " + path
	r.Header.Set(identity.ProjectHeader, projectID)
	r.Header.Set("Authorization", "Bearer token")
	if proof {
		r.Header.Set("X-GH-Identity-Proof", "secret")
	}
	return r
}

func TestProjectIdentityRoutes(t *testing.T) {
	for _, tc := range []struct {
		method     string
		path       string
		capability string
		proof      bool
	}{
		{"POST", "/identity/restricted/auth/login", "identity.auth.login", false},
		{"POST", "/identity/restricted/auth/forgot-password", "identity.auth.forgot", false},
		{"POST", "/identity/restricted/auth/refresh", "identity.auth.refresh", true},
		{"GET", "/identity/restricted/auth/recovery/validate", "identity.auth.recovery.validate", true},
		{"GET", "/identity/restricted/auth/invitations/validate", "identity.auth.invitation.validate", true},
		{"POST", "/identity/restricted/auth/recovery/exchange", "identity.auth.recovery.exchange", true},
		{"POST", "/identity/restricted/auth/invitations/exchange", "identity.auth.invitation.exchange", true},
		{"GET", "/identity/restricted/auth/reset-password/status", "identity.auth.reset.status", true},
		{"POST", "/identity/restricted/auth/reset-password", "identity.auth.reset", true},
		{"GET", "/identity/restricted/accounts/setup/status", "identity.auth.setup.status", true},
		{"POST", "/identity/restricted/accounts/setup", "identity.auth.setup", true},
	} {
		t.Run(tc.capability, func(t *testing.T) {
			v := &registry{project: projectID}
			r := projectRequest(tc.method, tc.path, tc.proof)
			ctx, err := identity.NewProject(v).VerifyWorkload(r.Context(), r)
			if err != nil {
				t.Fatal(err)
			}
			target := scope.Target{Level: scope.Project, ProjectID: projectID}
			if _, err := scope.Require(ctx, target, tc.capability); err != nil {
				t.Fatal(err)
			}
			if v.request.Target != target || v.request.Capability != tc.capability ||
				v.request.Method != tc.method || v.request.RequestURI != tc.path ||
				v.request.RequireDelegation || v.request.AllowInactiveTarget ||
				r.Header.Get(identity.ProjectHeader) != "" || (r.Header.Get("X-GH-Identity-Proof") != "") != tc.proof {
				t.Fatal("invalid verified project request")
			}
		})
	}
}

func TestProjectIdentityDenials(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*http.Request, *registry)
	}{
		{"foreign caller", func(_ *http.Request, v *registry) { v.project = "foreign" }},
		{"revoked grant", func(_ *http.Request, v *registry) { v.err = errors.New("denied") }},
		{"missing project", func(r *http.Request, _ *registry) { r.Header.Del(identity.ProjectHeader) }},
		{"invalid project", func(r *http.Request, _ *registry) { r.Header.Set(identity.ProjectHeader, "bad") }},
		{"duplicate project", func(r *http.Request, _ *registry) { r.Header.Add(identity.ProjectHeader, projectID) }},
		{"missing proof", func(r *http.Request, _ *registry) { r.Header.Del("X-GH-Identity-Proof") }},
		{"duplicate proof", func(r *http.Request, _ *registry) { r.Header.Add("X-GH-Identity-Proof", "secret") }},
		{"cookie", func(r *http.Request, _ *registry) { r.Header.Set("Cookie", "session=x") }},
		{"missing bearer", func(r *http.Request, _ *registry) { r.Header.Del("Authorization") }},
		{"wrong method", func(r *http.Request, _ *registry) { r.Method = http.MethodGet }},
		{"actor route", func(r *http.Request, _ *registry) { r.Pattern = "GET /identity/restricted/auth/me" }},
		{"unknown route", func(r *http.Request, _ *registry) { r.Pattern = "POST /identity/restricted/unknown" }},
		{"proof on login", func(r *http.Request, _ *registry) { r.Pattern = "POST /identity/restricted/auth/login" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := &registry{project: projectID}
			r := projectRequest("POST", "/identity/restricted/auth/refresh", true)
			tc.change(r, v)
			if ctx, err := identity.NewProject(v).VerifyWorkload(r.Context(), r); ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
				t.Fatalf("unauthorized request accepted: %v", err)
			}
		})
	}
	if _, err := identity.NewProject(nil).VerifyWorkload(context.Background(), nil); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("missing dependencies accepted")
	}
}
