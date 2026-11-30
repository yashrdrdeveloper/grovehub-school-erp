package impl

import (
	"encoding/json"
	"net/http"
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/controller/session/restricted"
)

type controller struct {
	actors session.AccessVerifier
}

var _ restricted.SessionController = (*controller)(nil)

func New(actors session.AccessVerifier) restricted.SessionController {
	return &controller{actors: actors}
}

// Resolve returns only the tenant selector after independently verifying
// the access proof against the authenticated project execution.
func (c *controller) Resolve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	execution, ok := scope.From(r.Context())
	if !ok || scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Project ||
		execution.Capability != "identity.auth.session.resolve" ||
		execution.PrincipalType != scope.Workload ||
		execution.CallerProjectID != execution.Target.ProjectID || c.actors == nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	values := r.Header.Values("X-GH-Identity-Proof")
	if len(values) != 1 || values[0] == "" || len(values[0]) > 2048 || strings.ContainsAny(values[0], " \t\r\n,;") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	proof := values[0]
	r.Header.Del("X-GH-Identity-Proof")
	actor, err := c.actors.VerifyAccess(r.Context(), proof)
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
}
