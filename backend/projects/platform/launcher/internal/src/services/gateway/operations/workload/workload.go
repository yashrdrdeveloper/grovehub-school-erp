package workload

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
	mail "grovehub/services/integration/client/mail"
)

const gmailWebhook = "POST /integrations/restricted/webhooks/gmail"

type delegatedIdentity interface {
	VerifyDelegatedSession(context.Context, string) (session.Principal, error)
	session.ProtectedRouteAuthorizer
	session.AccessVerifier
}

// @Service
type platformWorkloads struct {
	scoped          core.ScopedWorkloadVerifier
	policies        map[string]core.RoutePolicy
	webhook         core.WorkloadVerifier
}

type WorkloadConfig struct {
	Keys             []core.WorkloadKeyConfig
	Routes           map[string]core.RoutePolicy
}

// NewPlatformWorkloads uses explicit route grants. Empty config grants no
// service-to-service access. The existing Gmail webhook verifier stays isolated.
func NewPlatformWorkloads(raw string, _ delegatedIdentity, webhook core.WorkloadVerifier, _ ...session.TenantCheck) (core.WorkloadVerifier, error) {
	v := &platformWorkloads{webhook: webhook}

	if strings.TrimSpace(raw) == "" {
		return v, nil
	}

	var cfg WorkloadConfig
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("invalid workload configuration")
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errors.New("invalid trailing workload configuration")
	}

	// Mail diagnostics require a dedicated single-scope, nondelegating operator key.
	for _, key := range cfg.Keys {
		for _, scope := range key.Scopes {
			if scope == mail.ReconciliationScope ||
				key.Subject == mail.ReconciliationSubject ||
				key.Issuer == mail.ReconciliationSubject {
				if key.Subject != mail.ReconciliationSubject ||
					key.Issuer != mail.ReconciliationSubject ||
					key.AllowDelegation ||
					len(key.Scopes) != 1 ||
					scope != mail.ReconciliationScope {
					return nil, errors.New("invalid mail reconciliation workload key")
				}
			}
		}
	}

	credentials, err := core.NewEd25519Credentials(cfg.Keys)
	if err != nil {
		return nil, err
	}

	if len(cfg.Routes) == 0 {
		return nil, errors.New("no workload route policies")
	}

	for pattern, policy := range cfg.Routes {
		if pattern != "POST "+mail.ReconciliationPath || !policies.Validate(pattern, policy) {
			return nil, fmt.Errorf("invalid workload route policy: %s", pattern)
		}
	}
	for _, key := range cfg.Keys {
		for _, capability := range key.Scopes {
			if capability != mail.ReconciliationScope {
				return nil, errors.New("invalid static workload capability")
			}
		}
	}
	// The proof-based consumer boundary independently enforces actor presence.
	// The generic verifier must not require an unverified actor assertion.
	routes := make(map[string]core.RoutePolicy, len(cfg.Routes))
	for pattern, policy := range cfg.Routes {
		routes[pattern] = core.RoutePolicy{Scope: policy.Scope}
	}

	v.scoped = core.ScopedWorkloadVerifier{Credentials: credentials, Audience: "platform", Routes: routes}
	v.policies = cfg.Routes
	return v, nil
}

func (v *platformWorkloads) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil {
		return nil, core.ErrWorkloadDenied
	}

	if r.Pattern == gmailWebhook {
		if v.webhook == nil {
			return nil, core.ErrWorkloadDenied
		}
		return v.webhook.VerifyWorkload(ctx, r)
	}

	verified, err := v.scoped.VerifyWorkload(ctx, r)
	if err != nil {
		return nil, err
	}

	claims, authenticated := core.WorkloadFrom(verified)
	policy, granted := v.policies[r.Pattern]
	if !authenticated || !granted || len(claims.Scopes) != 1 || claims.Scopes[0] != policy.Scope {
		return nil, core.ErrWorkloadDenied
	}

	if r.Pattern == "POST "+mail.ReconciliationPath {
		if policy.RequireActor ||
			claims.Subject != mail.ReconciliationSubject ||
			claims.ActorGID != "" ||
			claims.TenantID != "" ||
			claims.SessionID != "" ||
			r.URL == nil ||
			r.URL.Path != mail.ReconciliationPath ||
			r.URL.RawPath != "" ||
			r.URL.RawQuery != "" ||
			r.URL.ForceQuery ||
			len(r.Header.Values("Cookie")) != 0 ||
			len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
			return nil, core.ErrWorkloadDenied
		}
		return verified, nil
	}

	return nil, core.ErrWorkloadDenied
}
