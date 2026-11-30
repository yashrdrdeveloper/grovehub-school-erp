package identity_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/identity"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
)

type fallbackVerifier struct{ calls int }

func (f *fallbackVerifier) VerifyWorkload(ctx context.Context, _ *http.Request) (context.Context, error) {
	f.calls++
	return ctx, nil
}

func TestRegistryIdentityDispatch(t *testing.T) {
	v := &registry{project: projectID}
	a := &actors{actor: session.Principal{
		ProjectID: projectID, TenantID: "tenant", AccountID: "account",
		SessionID: "session", SessionGeneration: 2,
	}}
	fallback := &fallbackVerifier{}
	gateway := identity.WithRegistry(v, a, fallback)
	for _, path := range []string{policies.SessionResolutionPath, "/identity/restricted/auth/login"} {
		r := projectRequest(http.MethodPost, path, path == policies.SessionResolutionPath)
		if _, err := gateway.VerifyWorkload(r.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := gateway.VerifyWorkload(context.Background(), request()); err != nil {
		t.Fatal(err)
	}
	v.err = errors.New("grant revoked")
	for _, r := range []*http.Request{projectRequest(http.MethodPost, "/identity/restricted/auth/login", false), request()} {
		if _, err := gateway.VerifyWorkload(r.Context(), r); !errors.Is(err, core.ErrWorkloadDenied) {
			t.Fatal("denied grant accepted")
		}
	}
	if fallback.calls != 0 {
		t.Fatal("Identity request reached legacy verifier")
	}
	r := request()
	r.Pattern = "GET /integrations/restricted/providers"
	if _, err := gateway.VerifyWorkload(r.Context(), r); err != nil || fallback.calls != 1 {
		t.Fatal("unrelated service not dispatched")
	}
	if _, err := gateway.VerifyWorkload(context.Background(), nil); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("nil request accepted")
	}
	if _, err := identity.WithRegistry(v, a, nil).VerifyWorkload(r.Context(), r); !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("unconfigured fallback accepted")
	}
}
