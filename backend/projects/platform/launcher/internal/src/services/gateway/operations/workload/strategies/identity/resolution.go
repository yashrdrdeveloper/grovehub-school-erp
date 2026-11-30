package identity

import (
	"context"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

// WithRegistry dispatches every registered Identity route exclusively to
// Registry. Denial never reaches the unrelated service verifier.
func WithRegistry(registry authorization.Verifier, actors ActorVerifier, next core.WorkloadVerifier) core.WorkloadVerifier {
	return &registryVerifier{project: NewProject(registry), delegated: NewDelegated(registry, actors), next: next}
}

type registryVerifier struct {
	project   *Project
	delegated *Delegated
	next      core.WorkloadVerifier
}

func (v *registryVerifier) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil {
		return nil, core.ErrWorkloadDenied
	}
	_, level, found := policies.IdentityRegistryPolicy(r.Pattern)
	if found {
		if level == scope.Project {
			return v.project.VerifyWorkload(ctx, r)
		}
		return v.delegated.VerifyWorkload(ctx, r)
	}
	if v.next == nil {
		return nil, core.ErrWorkloadDenied
	}
	return v.next.VerifyWorkload(ctx, r)
}
