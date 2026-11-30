package integration

import (
	"context"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/session"
	principal "grovehub/services/integration/client/principal"
	"grovehub/services/registry/client/authorization"
)

// Delegated authenticates Integration's tenant operations through live Registry
// grants. OAuth callbacks and workload-only operations are not accepted here.
// @Strategy
type Delegated struct {
	registry authorization.Verifier
	actors   session.AccessVerifier
}

var _ core.WorkloadVerifier = (*Delegated)(nil)

func NewDelegated(registry authorization.Verifier, actors session.AccessVerifier) *Delegated {
	return &Delegated{registry: registry, actors: actors}
}

func (s *Delegated) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil || r.URL == nil ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.RawPath != "" ||
		len(r.Header.Values(ProjectHeader)) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	policy, ok := policies.IntegrationActorPolicy(r.Pattern)
	if !ok {
		return nil, core.ErrWorkloadDenied
	}
	var integrationActor principal.VerifiedPrincipal
	verified, err := delegation.Verify(ctx, r, s.registry, s.actors, policy.Scope,
		func(_ context.Context, actor session.Principal, _ string) error {
			// Integration controllers independently enforce ownership and
			// administrator permissions for each operation.
			if actor.PersonGID == "" {
				return core.ErrWorkloadDenied
			}
			integrationActor = principal.VerifiedPrincipal{
				TenantID: actor.TenantID,
				ActorGID: actor.PersonGID,
			}
			return nil
		})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	// The callback runs only after delegation has authenticated the actor and
	// workload. Use that same verified actor rather than rereading context.
	return principal.WithVerifiedPrincipal(verified, integrationActor), nil
}
