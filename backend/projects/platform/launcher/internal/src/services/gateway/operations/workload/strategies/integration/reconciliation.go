package integration

import (
	"context"
	"net/http"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/client/mail"
	"grovehub/services/registry/client/authorization"
)

// Reconciliation authorizes the platform-owned, cross-tenant diagnostic
// operation. No consuming project or user can inherit this global permission.
// @Strategy
type Reconciliation struct {
	registry authorization.Verifier
}

var _ core.WorkloadVerifier = (*Reconciliation)(nil)

func NewReconciliation(registry authorization.Verifier) *Reconciliation {
	return &Reconciliation{registry: registry}
}

func (s *Reconciliation) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil || r == nil || r.URL == nil ||
		r.Pattern != "POST "+mail.ReconciliationPath || r.Method != http.MethodPost ||
		r.URL.Path != mail.ReconciliationPath || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery || len(r.Header.Values(ProjectHeader)) != 0 {
		return nil, core.ErrWorkloadDenied
	}
	target := scope.Target{Level: scope.Platform}
	verified, err := authorization.AuthorizeHTTP(ctx, r, s.registry, authorization.HTTPPolicy{
		Target: target, Capability: mail.ReconciliationScope,
	})
	if err != nil {
		return nil, core.ErrWorkloadDenied
	}
	execution, err := scope.Require(verified, target, mail.ReconciliationScope)
	if err != nil || execution.PrincipalType != scope.Workload || execution.CallerProjectID != "" {
		return nil, core.ErrWorkloadDenied
	}
	return verified, nil
}
