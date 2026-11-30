package workload

import (
	"context"
	"errors"
	"net/http"
	"strings"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
)

const gmailWebhook = "POST /integrations/restricted/webhooks/gmail"

type delegatedIdentity interface {
	VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	session.ProtectedRouteAuthorizer
	session.AccessVerifier
}

// @Service
type platformWorkloads struct {
	webhook core.WorkloadVerifier
}

// NewPlatformWorkloads permits only the provider-authenticated Gmail webhook.
// Reject old nonempty configuration rather than silently accepting stale keys.
func NewPlatformWorkloads(raw string, _ delegatedIdentity, webhook core.WorkloadVerifier, _ ...session.TenantCheck) (core.WorkloadVerifier, error) {
	if strings.TrimSpace(raw) != "" {
		return nil, errors.New("static Platform workload configuration is no longer supported")
	}
	return &platformWorkloads{webhook: webhook}, nil
}

func (v *platformWorkloads) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil ||
		r.Pattern != gmailWebhook || r.Method != http.MethodPost ||
		r.URL.Path != "/integrations/restricted/webhooks/gmail" || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || v.webhook == nil {
		return nil, core.ErrWorkloadDenied
	}
	return v.webhook.VerifyWorkload(ctx, r)
}
