package integration_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/integration"
	core "grovehub/libs/core/gateway"
)

type providerVerifier struct {
	ctx   context.Context
	err   error
	calls int
}

func (p *providerVerifier) VerifyWorkload(context.Context, *http.Request) (context.Context, error) {
	p.calls++
	return p.ctx, p.err
}

func TestWebhookProviderBoundary(t *testing.T) {
	const path = "/integrations/restricted/webhooks/gmail"
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.Pattern = "POST /other" },
		func(r *http.Request) { r.Method = http.MethodGet },
		func(r *http.Request) { r.URL.Path = "/other" },
		func(r *http.Request) { r.URL.RawPath = "/other" },
		func(r *http.Request) { r.URL.RawQuery = "tenant=other" },
		func(r *http.Request) { r.URL.ForceQuery = true },
		func(r *http.Request) { r.Header.Set("Cookie", "session=secret") },
		func(r *http.Request) { r.Header.Set("X-GH-Identity-Proof", "secret") },
		func(r *http.Request) { r.Header.Set(integration.ProjectHeader, "project") },
		func(r *http.Request) { r.URL = nil },
	} {
		p := &providerVerifier{ctx: context.Background()}
		r := httptest.NewRequest(http.MethodPost, path, nil)
		r.Pattern = "POST " + path
		change(r)
		result, err := integration.NewWebhook(p).VerifyWorkload(r.Context(), r)
		if result != nil || !errors.Is(err, core.ErrWorkloadDenied) || p.calls != 0 {
			t.Fatalf("invalid request reached provider: %v", err)
		}
	}
	r := httptest.NewRequest(http.MethodPost, path, nil)
	r.Pattern = "POST " + path
	for _, p := range []*providerVerifier{
		{err: errors.New("denied")},
		{},
		{ctx: cancelled},
	} {
		result, err := integration.NewWebhook(p).VerifyWorkload(r.Context(), r)
		if result != nil || !errors.Is(err, core.ErrWorkloadDenied) || p.calls != 1 {
			t.Fatalf("invalid provider result accepted: %v", err)
		}
	}
	p := &providerVerifier{ctx: r.Context()}
	result, err := integration.NewWebhook(p).VerifyWorkload(r.Context(), r)
	if err != nil || result != r.Context() || p.calls != 1 {
		t.Fatalf("valid provider request denied: %v", err)
	}
	for _, ctx := range []context.Context{nil, cancelled} {
		result, err := integration.NewWebhook(p).VerifyWorkload(ctx, r)
		if result != nil || !errors.Is(err, core.ErrWorkloadDenied) || p.calls != 1 {
			t.Fatal("invalid context accepted")
		}
	}
	result, err = integration.NewWebhook(nil).VerifyWorkload(r.Context(), r)
	if result != nil || !errors.Is(err, core.ErrWorkloadDenied) {
		t.Fatal("missing provider accepted")
	}
	result, err = integration.NewWebhook(p).VerifyWorkload(r.Context(), nil)
	if result != nil || !errors.Is(err, core.ErrWorkloadDenied) || p.calls != 1 {
		t.Fatal("nil request accepted")
	}
}
