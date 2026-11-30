package identity

import (
	"context"
	"net/http"
	"strings"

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
// It is a standalone strategy until project clients sign tenant-bound calls.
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
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil || s.registry == nil || s.actors == nil {
		return nil, core.ErrWorkloadDenied
	}
	capability, level, ok := policies.IdentityRegistryPolicy(r.Pattern)
	method, _, explicit := strings.Cut(r.Pattern, " ")
	if !ok || level != scope.Tenant || !explicit || method != r.Method || len(r.Header.Values("Cookie")) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	proof, ok := singleSecret(r.Header.Values("X-GH-Identity-Proof"))
	if !ok {
		return nil, core.ErrWorkloadDenied
	}
	bearer := r.Header.Values("Authorization")
	if len(bearer) != 1 {
		return nil, core.ErrWorkloadDenied
	}
	scheme, token, ok := strings.Cut(bearer[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return nil, core.ErrWorkloadDenied
	}
	token, ok = singleSecret([]string{token})
	if !ok {
		return nil, core.ErrWorkloadDenied
	}

	actor, err := s.actors.VerifyAccess(ctx, proof)
	if err != nil || actor.AccountID == "" || actor.SessionID == "" || actor.SessionGeneration < 1 {
		return nil, core.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: actor.ProjectID, TenantID: actor.TenantID}
	if scope.ValidateTarget(target) != nil {
		return nil, core.ErrWorkloadDenied
	}
	// The target is derived from the independently verified session, not headers.
	verified, err := s.registry.Verify(ctx, authorization.Request{
		Token:             token,
		Target:            target,
		Capability:        capability,
		Method:            r.Method,
		RequestURI:        r.URL.RequestURI(),
		RequireDelegation: true,
	})
	if err != nil || verified == nil || verified.Err() != nil || ctx.Err() != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, capability)
	if err != nil || scope.ValidateExecution(execution) != nil || execution.PrincipalType != scope.Workload ||
		execution.CallerProjectID != target.ProjectID {
		return nil, core.ErrWorkloadDenied
	}
	verified = session.WithPrincipal(verified, actor)
	// Identity's existing RBAC policy keys are still protected route templates.
	if err := s.actors.AuthorizeProtectedRoute(verified, strings.Replace(r.Pattern, "/restricted/", "/protected/", 1)); err != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution.PrincipalType = scope.User
	execution.PrincipalID = actor.AccountID
	execution.SessionID = actor.SessionID
	result, err := scope.WithVerifiedExecution(verified, execution)
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	r.Header.Del("X-GH-Identity-Proof")
	return result, nil
}

func singleSecret(values []string) (string, bool) {
	if len(values) != 1 || len(values[0]) == 0 || len(values[0]) > 2048 || strings.ContainsAny(values[0], " \t\r\n,;") {
		return "", false
	}
	return values[0], true
}
