package audit

import (
	"context"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

const SearchPath = "/audit/restricted/search"
const SearchPattern = "POST " + SearchPath
const SearchCapability = "audit.search"
const protectedSearchPattern = "POST /audit/protected/search"

type ActorVerifier interface {
	session.AccessVerifier
	session.ProtectedRouteAuthorizer
}

// @Strategy
type search struct {
	registry authorization.Verifier
	actors   ActorVerifier
	next     core.WorkloadVerifier
}

var _ core.WorkloadVerifier = (*search)(nil)

// WithRegistry dispatches delegated Audit search exclusively to the live grant
// boundary. Scoped workload-only Audit routes retain service-owned policies.
func WithRegistry(registry authorization.Verifier, actors ActorVerifier, next core.WorkloadVerifier) core.WorkloadVerifier {
	return &search{registry: registry, actors: actors, next: next}
}

func (s *search) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil {
		return nil, core.ErrWorkloadDenied
	}
	if r.Pattern != SearchPattern {
		if r.URL.Path == SearchPath || s.next == nil {
			return nil, core.ErrWorkloadDenied
		}
		return s.next.VerifyWorkload(ctx, r)
	}
	if s.actors == nil || r.Method != http.MethodPost || r.URL.Path != SearchPath ||
		r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery ||
		len(r.Header.Values("X-GH-Project-ID")) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	return delegation.Verify(ctx, r, s.registry, s.actors, SearchCapability,
		func(verified context.Context, actor session.Principal, _ string) error {
			if session.CheckTenantSession(verified, actor.TenantID, actor.SessionGeneration) != nil {
				return core.ErrWorkloadDenied
			}
			return s.actors.AuthorizeProtectedRoute(verified, protectedSearchPattern)
		})
}
