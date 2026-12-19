package impl

import (
	"encoding/json"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/session/restricted"
	"grovehub/services/identity/internal/app/controller/session/restricted/helpers"
	dto "grovehub/services/identity/internal/app/dto/session"
)

type controller struct{ actors session.AccessVerifier }

var _ restricted.SessionController = (*controller)(nil)

func New(actors session.AccessVerifier) restricted.SessionController {
	return &controller{actors: actors}
}

// Resolve returns only the tenant selector after independently verifying
// the access proof against the authenticated project execution.
func (c *controller) Resolve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(constants.CacheControl, constants.NoStore)
	execution, err := helpers.RequireExecution(r.Context())
	if err != nil || utils.IsNull(c) || utils.IsNull(c.actors) {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	proof, err := helpers.ConsumeProof(r)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	actor, err := c.actors.VerifyAccess(r.Context(), proof)
	if err != nil || helpers.ValidateActor(r.Context(), actor, execution) != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	w.Header().Set(constants.ContentType, constants.JSONContentType)
	_ = json.NewEncoder(w).Encode(dto.ResolveResponse{
		ProjectID: execution.Target.ProjectID, AccountID: actor.AccountID,
		PersonGID: actor.PersonGID, TenantID: actor.TenantID, SessionID: actor.SessionID,
		SessionGeneration: actor.SessionGeneration, Admin: actor.Admin,
		AuthenticatedAt: actor.AuthenticatedAt,
	})
}
