package identity

import (
	"context"
	"net/http"
	"strings"

	"grovehub/launcher/internal/src/services/gateway/operations/workload/strategies/delegation"
	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/registry/client/authorization"
)

// ProjectHeader is an untrusted target selector, never a caller identity.
// The Registry must verify the same target in the signed credential and grant.
const ProjectHeader = "X-GH-Project-ID"

// Project verifies the pre-session Identity workload operations. It requires a
// signed project-bound credential on every request.
type Project struct {
	registry authorization.Verifier
}

var _ core.WorkloadVerifier = (*Project)(nil)

func NewProject(registry authorization.Verifier) *Project {
	return &Project{registry: registry}
}

func (s *Project) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil || s.registry == nil {
		return nil, core.ErrWorkloadDenied
	}
	capability, level, found := policies.IdentityRegistryPolicy(r.Pattern)
	method, _, explicit := strings.Cut(r.Pattern, " ")
	if !found || level != scope.Project || !explicit || method != r.Method ||
		len(r.Header.Values("Cookie")) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	project, ok := delegation.SingleSecret(r.Header.Values(ProjectHeader))
	if !ok || utils.ValidateUUID(project) != nil {
		return nil, core.ErrWorkloadDenied
	}

	_, _, required := policies.IdentityProofFormat(r.Pattern)
	proofs := r.Header.Values("X-GH-Identity-Proof")
	if required || r.Pattern == policies.SessionResolutionPattern {
		if _, ok := delegation.SingleSecret(proofs); !ok {
			return nil, core.ErrWorkloadDenied
		}
	} else if len(proofs) != 0 {
		return nil, core.ErrWorkloadDenied
	}

	// Strip the opaque proof only from the authorization copy. It remains
	// available to the authenticated controller adapter on the original.
	workloadRequest := r.Clone(ctx)
	workloadRequest.Header.Del("X-GH-Identity-Proof")
	target := scope.Target{Level: scope.Project, ProjectID: project}
	verified, err := authorization.AuthorizeHTTP(ctx, workloadRequest, s.registry, authorization.HTTPPolicy{
		Target:     target,
		Capability: capability,
	})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, capability)
	if err != nil || execution.CallerProjectID != project {
		return nil, core.ErrWorkloadDenied
	}

	r.Header.Del(ProjectHeader)
	return verified, nil
}
