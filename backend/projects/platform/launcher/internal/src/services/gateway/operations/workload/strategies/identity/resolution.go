package identity

import (
	"context"
	"encoding/json"
	"net/http"

	"grovehub/launcher/internal/src/services/gateway/policies"
	core "grovehub/libs/core/gateway"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

// WithSessionResolution dispatches the resolution endpoint exclusively to
// Registry. No legacy credential can authorize this endpoint.
func WithSessionResolution(registry authorization.Verifier, next core.WorkloadVerifier) core.WorkloadVerifier {
	return &resolutionVerifier{project: NewProject(registry), next: next}
}

type resolutionVerifier struct {
	project *Project
	next    core.WorkloadVerifier
}

func (v *resolutionVerifier) VerifyWorkload(ctx context.Context, r *http.Request) (context.Context, error) {
	if r == nil {
		return nil, core.ErrWorkloadDenied
	}
	if r.Pattern == policies.SessionResolutionPattern {
		return v.project.VerifyWorkload(ctx, r)
	}
	if v.next == nil {
		return nil, core.ErrWorkloadDenied
	}
	return v.next.VerifyWorkload(ctx, r)
}

// RegisterSessionResolution registers the restricted bootstrap operation.
// It returns only a tenant selector, never a session or user credential.
func RegisterSessionResolution(mux *http.ServeMux, actors session.AccessVerifier) {
	mux.HandleFunc(policies.SessionResolutionPattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		execution, ok := scope.From(r.Context())
		if !ok || scope.ValidateExecution(execution) != nil ||
			execution.Target.Level != scope.Project ||
			execution.Capability != policies.SessionResolutionCapability ||
			execution.PrincipalType != scope.Workload ||
			execution.CallerProjectID != execution.Target.ProjectID || actors == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		proof, ok := singleSecret(r.Header.Values("X-GH-Identity-Proof"))
		if !ok {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		r.Header.Del("X-GH-Identity-Proof")
		actor, err := actors.VerifyAccess(r.Context(), proof)
		if err != nil || actor.ProjectID != execution.Target.ProjectID ||
			utils.ValidateUUID(actor.TenantID) != nil || actor.AccountID == "" ||
			actor.SessionID == "" || actor.SessionGeneration < 1 || r.Context().Err() != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			TenantID string `json:"tenantId"`
		}{TenantID: actor.TenantID})
	})
}
