// Package impl verifies tenant-scoped workload grants and independently
// authenticated user proofs for restricted service operations.
package impl

import (
	"context"
	"net/http"
	"strings"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// AuthorizeActor applies the owning service's user policy after both the
// session and the exact Registry grant have been independently verified.
type AuthorizeActor func(context.Context, session.Principal, string) error

// Verify binds an authenticated user to the caller's live tenant grant. The
// capability must be selected by the owning service's exact route policy.
func Verify(ctx context.Context, r *http.Request, registry authorization.Verifier, actors session.AccessVerifier, capability string, authorize AuthorizeActor) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil || utils.IsNull(registry) || utils.IsNull(actors) || authorize == nil || capability == "" {
		return nil, core.ErrWorkloadDenied
	}
	method, path, explicit := strings.Cut(r.Pattern, " ")
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if !explicit || method != r.Method || !strings.HasPrefix(path, "/") || len(parts) < 3 || parts[0] == "" || parts[1] != "restricted" || len(r.Header.Values("Cookie")) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	proof, ok := SingleSecret(r.Header.Values("X-GH-Identity-Proof"))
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
	token, ok = SingleSecret([]string{token})
	if !ok {
		return nil, core.ErrWorkloadDenied
	}

	actor, err := actors.VerifyAccess(ctx, proof)
	if err != nil || actor.AccountID == "" || actor.SessionID == "" || actor.SessionGeneration < 1 {
		return nil, core.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: actor.ProjectID, TenantID: actor.TenantID}
	if scope.ValidateTarget(target) != nil {
		return nil, core.ErrWorkloadDenied
	}
	// The target is derived from the independently verified session, not headers.
	verified, err := registry.Verify(ctx, authorization.Request{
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
	execution.PrincipalType = scope.User
	execution.PrincipalID = actor.AccountID
	execution.SessionID = actor.SessionID
	result, err := scope.WithVerifiedExecution(verified, execution)
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	if err := authorize(result, actor, r.Pattern); err != nil {
		return nil, core.ErrWorkloadDenied
	}
	r.Header.Del("X-GH-Identity-Proof")
	return result, nil
}

// SingleSecret rejects missing, ambiguous and malformed proof or bearer values.
func SingleSecret(values []string) (string, bool) {
	if len(values) != 1 || len(values[0]) == 0 || len(values[0]) > 2048 || strings.ContainsAny(values[0], " \t\r\n,;") {
		return "", false
	}
	return values[0], true
}
