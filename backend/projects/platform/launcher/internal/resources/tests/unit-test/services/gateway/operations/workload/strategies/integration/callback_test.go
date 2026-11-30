package integration_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
)

func TestRegistryOAuthCallback(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	path := "/integrations/restricted/connections/oauth/gmail/callback?code=code&state=" + base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, tc := range []struct {
		name   string
		change func(*http.Request, *grantVerifier)
		deny   bool
	}{
		{"valid", nil, false},
		{"foreign project", func(_ *http.Request, v *grantVerifier) { v.caller = "other" }, true},
		{"revoked grant", func(_ *http.Request, v *grantVerifier) { v.deny = true }, true},
		{"missing selector", func(r *http.Request, _ *grantVerifier) { r.Header.Del(integration.ProjectHeader) }, true},
		{"duplicate selector", func(r *http.Request, _ *grantVerifier) { r.Header.Add(integration.ProjectHeader, project) }, true},
		{"browser proof", func(r *http.Request, _ *grantVerifier) { r.Header.Set("X-GH-Identity-Proof", "secret") }, true},
		{"browser cookie", func(r *http.Request, _ *grantVerifier) { r.Header.Set("Cookie", "secret=x") }, true},
		{"duplicate state", func(r *http.Request, _ *grantVerifier) { r.URL.RawQuery += "&state=other" }, true},
		{"bad encoding", func(r *http.Request, _ *grantVerifier) { r.URL.RawQuery += "&x=%zz" }, true},
		{"invalid state", func(r *http.Request, _ *grantVerifier) { r.URL.RawQuery = "code=x&state=bad" }, true},
		{"wrong method", func(r *http.Request, _ *grantVerifier) { r.Method = http.MethodPost }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, path, nil)
			r.Pattern = integration.CallbackPattern
			r.Header.Set("Authorization", "Bearer token")
			r.Header.Set(integration.ProjectHeader, project)
			v := &grantVerifier{caller: project}
			if tc.change != nil {
				tc.change(r, v)
			}
			ctx, err := integration.NewCallback(v).VerifyWorkload(r.Context(), r)
			if tc.deny {
				if ctx != nil || !errors.Is(err, core.ErrWorkloadDenied) {
					t.Fatalf("unexpected authorization: %v", err)
				}
				return
			}
			target := scope.Target{Level: scope.Project, ProjectID: project}
			if err != nil {
				t.Fatal(err)
			}
			execution, err := scope.Require(ctx, target, integration.CallbackCapability)
			if err != nil || execution.PrincipalType != scope.Workload ||
				v.request.RequireDelegation || v.request.Target != target ||
				v.request.RequestURI != r.URL.RequestURI() || r.Header.Get(integration.ProjectHeader) != "" {
				t.Fatalf("invalid callback execution: %+v, %v", execution, err)
			}
		})
	}
}
