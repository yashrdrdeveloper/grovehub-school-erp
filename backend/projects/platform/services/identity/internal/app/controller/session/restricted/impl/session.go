package impl

import (
	"strings"

	"encoding/json"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/controller/constants"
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
	w.Header().Set(constants.CacheControl, constants.NoStore)
	execution, ok := scope.From(r.Context())
	if !ok || scope.ValidateExecution(execution) != nil ||
		utils.IsNotEqual(execution.Target.Level, scope.Project) ||
		utils.IsNotEqual(execution.Capability, constants.SessionResolve) ||
		utils.IsNotEqual(execution.PrincipalType, scope.Workload) ||
		utils.IsNotEqual(execution.CallerProjectID, execution.Target.ProjectID) || utils.IsNull(c.actors) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	values := r.Header.Values(constants.ProofHeader)
	if utils.IsNotEqual(len(values), 1) || utils.IsEmpty(values[0]) || len(values[0]) > constants.MaxProofBytes || strings.ContainsAny(values[0], " \t\r\n,;") {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	proof := values[0]
	r.Header.Del(constants.ProofHeader)
	actor, err := c.actors.VerifyAccess(r.Context(), proof)
	if err != nil || utils.IsNotEqual(actor.ProjectID, execution.Target.ProjectID) ||
		utils.ValidateUUID(actor.TenantID) != nil || utils.IsEmpty(actor.AccountID) ||
		utils.IsEmpty(actor.SessionID) || actor.SessionGeneration < 1 || r.Context().Err() != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set(constants.ContentType, constants.JSONContentType)
	_ = json.NewEncoder(w).Encode(struct {
		TenantID string `json:"tenantId"`
	}{TenantID: actor.TenantID})
}
