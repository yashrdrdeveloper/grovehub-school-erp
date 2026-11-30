package foundation_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload"
	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/foundation"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

type liveRegistry struct {
	request authorization.Request
	calls   int
	err     error
}

func (v *liveRegistry) Verify(ctx context.Context, request authorization.Request) (context.Context, error) {
	v.request = request
	v.calls++
	if v.err != nil {
		return nil, v.err
	}
	const workloadID = "11111111-1111-4111-8111-111111111111"
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: request.Target, Capability: request.Capability,
		PrincipalType: scope.Workload, PrincipalID: workloadID, WorkloadID: workloadID,
	})
}

type fallback struct{ calls int }

func (f *fallback) VerifyWorkload(ctx context.Context, _ *http.Request) (context.Context, error) {
	f.calls++
	return ctx, nil
}

func TestRegistryFoundationRoutes(t *testing.T) {
	registry, next := &liveRegistry{}, &fallback{}
	verifier := foundation.WithRegistry(registry, next)
	for _, tc := range []struct{ method, pattern, path, capability string }{
		{"POST", "/foundation/restricted/persons", "/foundation/restricted/persons", "foundation.persons.create"},
		{"GET", "/foundation/restricted/persons/{gid}", "/foundation/restricted/persons/id", "foundation.persons.get"},
		{"PATCH", "/foundation/restricted/persons/{gid}", "/foundation/restricted/persons/id", "foundation.persons.update"},
		{"POST", "/foundation/restricted/persons/search", "/foundation/restricted/persons/search", "foundation.persons.search"},
		{"PATCH", "/foundation/restricted/persons/{gid}/deactivate", "/foundation/restricted/persons/id/deactivate", "foundation.persons.deactivate"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Pattern = tc.method + " " + tc.pattern
		r.Header.Set("Authorization", "Bearer token")
		ctx, err := verifier.VerifyWorkload(r.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		if registry.request.Capability != tc.capability ||
			registry.request.Target != (scope.Target{Level: scope.Platform}) ||
			registry.request.Method != tc.method || registry.request.RequestURI != tc.path {
			t.Fatalf("unexpected request: %+v", registry.request)
		}
		if _, err := scope.Require(ctx, registry.request.Target, tc.capability); err != nil {
			t.Fatal(err)
		}
	}
	if registry.calls != 5 || next.calls != 0 {
		t.Fatal("Foundation verification fell through")
	}
	registry.err = errors.New("grant revoked")
	r := httptest.NewRequest("POST", "/foundation/restricted/persons", nil)
	r.Pattern = "POST /foundation/restricted/persons"
	r.Header.Set("Authorization", "Bearer token")
	if _, err := verifier.VerifyWorkload(r.Context(), r); !errors.Is(err, core.ErrWorkloadDenied) || next.calls != 0 {
		t.Fatal("revoked grant did not fail closed")
	}
	registry.err = nil
	for _, header := range []string{"Cookie", "X-GH-Identity-Proof"} {
		r.Header.Set(header, "forged")
		if _, err := verifier.VerifyWorkload(r.Context(), r); !errors.Is(err, core.ErrWorkloadDenied) {
			t.Fatal("browser proof accepted")
		}
		r.Header.Del(header)
	}
	r.Pattern = "POST /identity/restricted/auth/login"
	if _, err := verifier.VerifyWorkload(r.Context(), r); err != nil || next.calls != 1 {
		t.Fatal("unrelated route did not reach its own verifier")
	}
}

func TestFoundationHasNoStaticGrantFallback(t *testing.T) {
	r := httptest.NewRequest("POST", "/foundation/restricted/persons", nil)
	r.Pattern = "POST /foundation/restricted/persons"
	r.Header.Set("Authorization", "Bearer token")
	next := &fallback{}
	if _, err := foundation.WithRegistry(nil, next).VerifyWorkload(r.Context(), r); !errors.Is(err, core.ErrWorkloadDenied) || next.calls != 0 {
		t.Fatal("missing Registry allowed Foundation")
	}
	v, err := workload.NewPlatformWorkloads("", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.VerifyWorkload(r.Context(), r); err == nil {
		t.Fatal("legacy gateway authorized Foundation")
	}
}

func TestFoundationInvalidDispatch(t *testing.T) {
	v := foundation.WithRegistry(nil, nil)
	ctx := context.Background()
	for _, r := range []*http.Request{nil, {}, httptest.NewRequest("GET", "/unknown", nil)} {
		if _, err := v.VerifyWorkload(ctx, r); !errors.Is(err, core.ErrWorkloadDenied) {
			t.Fatal("invalid dispatch accepted")
		}
	}
	r := httptest.NewRequest("GET", "/foundation/restricted/persons", nil)
	r.Pattern = "POST /foundation/restricted/persons"
	if _, err := v.VerifyWorkload(ctx, r); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("wrong method accepted")
	}
}
