package integration

import (
	"context"
	"net/http"

	core "grovehub/libs/core/gateway"
)

// Webhook accepts only the exact provider-authenticated Gmail push route.
// It is never a fallback for a failed Registry grant.
// @Strategy
type Webhook struct {
	provider core.WorkloadVerifier
}

var _ core.WorkloadVerifier = (*Webhook)(nil)

func NewWebhook(provider core.WorkloadVerifier) *Webhook {
	return &Webhook{provider: provider}
}

func (s *Webhook) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil ||
		r.Pattern != webhookPattern || r.Method != http.MethodPost ||
		r.URL.Path != "/integrations/restricted/webhooks/gmail" || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || s.provider == nil ||
		len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("X-GH-Identity-Proof")) != 0 ||
		len(r.Header.Values(ProjectHeader)) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	verified, err := s.provider.VerifyWorkload(ctx, r)
	if err != nil || verified == nil || verified.Err() != nil {
		return nil, core.ErrWorkloadDenied
	}
	return verified, nil
}
