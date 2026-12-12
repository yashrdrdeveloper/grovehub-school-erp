package helpers_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	platformauthorization "grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
	"grovehub/services/registry/internal/app/controller/helpers"
)

type verifier struct {
	request   platformauthorization.Request
	calls     int
	principal scope.PrincipalType
	err       error
}

func (v *verifier) Verify(ctx context.Context, request platformauthorization.Request) (context.Context, error) {
	v.calls++
	v.request = request
	if v.err != nil {
		return nil, v.err
	}
	execution := scope.Execution{
		Target:        request.Target,
		Capability:    request.Capability,
		PrincipalType: v.principal,
		PrincipalID:   "executor",
	}
	if v.principal == scope.Workload {
		execution.WorkloadID = "executor"
	}
	return scope.WithVerifiedExecution(ctx, execution)
}

func (v *verifier) TenantState(context.Context, string, string) (authorization.TenantState, error) {
	return authorization.TenantState{}, scope.ErrDenied
}

func TestAuthorizeBindsRoutePolicy(t *testing.T) {
	r := httptest.NewRequest(http.MethodPatch, "/registry/restricted/projects/project/tenants/tenant/status?mode=test", nil)
	r.SetPathValue("projectId", "project")
	r.SetPathValue("tenantId", "tenant")
	r.Header.Set("Authorization", "Bearer signed-token")
	r.Header.Set("X-Project-ID", "forged")
	r.Header.Set("X-Tenant-ID", "forged")
	v := &verifier{principal: scope.Workload}
	policy := helpers.Policy{
		Target:              helpers.TenantTarget(r),
		Capability:          "registry.tenant.status",
		AllowInactiveTarget: true,
	}
	ctx, err := helpers.Authorize(r.Context(), r, v, policy)
	if err != nil {
		t.Fatal(err)
	}
	expected := platformauthorization.Request{
		Token:               "signed-token",
		Target:              scope.Target{Level: scope.Tenant, ProjectID: "project", TenantID: "tenant"},
		Capability:          policy.Capability,
		Method:              http.MethodPatch,
		RequestURI:          r.URL.RequestURI(),
		AllowInactiveTarget: true,
	}
	if v.request != expected {
		t.Fatalf("wrong verification request: %+v", v.request)
	}
	if _, err := scope.Require(ctx, expected.Target, expected.Capability); err != nil {
		t.Fatal(err)
	}
	if target := helpers.ProjectTarget(r); target != (scope.Target{Level: scope.Project, ProjectID: "project"}) {
		t.Fatalf("wrong project target: %+v", target)
	}
}

func TestAuthorizeRejectsInvalidCredentials(t *testing.T) {
	for _, headers := range [][]string{
		nil,
		{"Basic token"},
		{"Bearer "},
		{"Bearer one two"},
		{"Bearer one,two"},
		{"Bearer one", "Bearer two"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/registry/restricted/projects/project", nil)
		for _, header := range headers {
			r.Header.Add("Authorization", header)
		}
		v := &verifier{principal: scope.Workload}
		policy := helpers.Policy{Target: scope.Target{Level: scope.Project, ProjectID: "project"}, Capability: "registry.project.read"}
		if _, err := helpers.Authorize(r.Context(), r, v, policy); !errors.Is(err, scope.ErrDenied) || v.calls != 0 {
			t.Fatalf("invalid headers accepted: %v", headers)
		}
	}
	r := httptest.NewRequest(http.MethodGet, "/registry/restricted/projects/project", nil)
	r.Header.Set("Authorization", "Bearer token")
	policy := helpers.Policy{Target: scope.Target{Level: scope.Project, ProjectID: "project"}, Capability: "registry.project.read"}
	for _, v := range []*verifier{
		{principal: scope.System},
		{principal: scope.Workload, err: errors.New("unavailable")},
	} {
		if _, err := helpers.Authorize(r.Context(), r, v, policy); !errors.Is(err, scope.ErrDenied) {
			t.Fatal("non-workload or failed verification accepted")
		}
	}
	if _, err := helpers.Authorize(r.Context(), r, nil, policy); !errors.Is(err, scope.ErrDenied) {
		t.Fatal("missing verifier accepted")
	}
}
