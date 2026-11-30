package foundation

import (
	"context"
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

// WithRegistry routes global Foundation operations exclusively through live
// Registry grants. A denied Foundation request never reaches the next verifier.
func WithRegistry(verifier authorization.Verifier, next core.WorkloadVerifier) core.WorkloadVerifier {
	return &strategy{registry: verifier, next: next}
}

// @Strategy
type strategy struct {
	registry authorization.Verifier
	next     core.WorkloadVerifier
}

var _ core.WorkloadVerifier = (*strategy)(nil)

func (s *strategy) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil || r.URL == nil {
		return nil, core.ErrWorkloadDenied
	}
	if !policies.IsFoundationRoute(r.Pattern) {
		if s.next == nil {
			return nil, core.ErrWorkloadDenied
		}
		return s.next.VerifyWorkload(ctx, r)
	}
	method, _, ok := strings.Cut(r.Pattern, " ")
	policy, found := policies.Find(r.Pattern)
	if !ok || method != r.Method || !found || policy.RequireActor {
		return nil, core.ErrWorkloadDenied
	}
	verified, err := authorization.AuthorizeHTTP(ctx, r, s.registry, authorization.HTTPPolicy{
		Target:     scope.Target{Level: scope.Platform},
		Capability: policy.Scope,
	})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	return verified, nil
}
