package identity

import (
	"context"
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

// ActorVerifier independently verifies an access secret and the user's route
// permissions. A workload credential alone never establishes a user identity.
type ActorVerifier interface {
	session.AccessVerifier
	session.ProtectedRouteAuthorizer
}

// Delegated verifies exact tenant grants for actor-required Identity routes.
// No static credential or asserted actor is accepted by this strategy.
type Delegated struct {
	registry authorization.Verifier
	actors   ActorVerifier
}

var _ core.WorkloadVerifier = (*Delegated)(nil)

func NewDelegated(registry authorization.Verifier, actors ActorVerifier) *Delegated {
	return &Delegated{registry: registry, actors: actors}
}

func (s *Delegated) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil || s.actors == nil {
		return nil, core.ErrWorkloadDenied
	}
	capability, level, ok := policies.IdentityRegistryPolicy(r.Pattern)
	if !ok || level != scope.Tenant {
		return nil, core.ErrWorkloadDenied
	}
	return delegation.Verify(ctx, r, s.registry, s.actors, capability,
		func(verified context.Context, _ session.Principal, pattern string) error {
			// Identity's RBAC policy keys remain protected route templates.
			return s.actors.AuthorizeProtectedRoute(verified, strings.Replace(pattern, "/restricted/", "/protected/", 1))
		})
}
