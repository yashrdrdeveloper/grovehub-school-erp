package impl

import (
	"net/http"

	"grovehub/libs/platform/scope"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	eventconstants "grovehub/services/integration/internal/app/constants/authorization"

	coreerrors "grovehub/libs/core/errors"
	integrationconfig "grovehub/services/integration/internal/app/config"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
	integrationservices "grovehub/services/integration/internal/app/services/connection"
)

type Controller struct {
	service     integrationservices.ConnectionService
	verifier    *gmail.PushVerifier
	pushEnabled bool
}

var _ webhookrestricted.WebhookController = (*Controller)(nil)

func New(service integrationservices.ConnectionService, config integrationconfig.GmailPush) webhookrestricted.WebhookController {
	return &Controller{
		service:     service,
		verifier:    gmail.NewPushVerifier(config.Audience, config.ServiceAccount),
		pushEnabled: config.Enabled(),
	}
}

func writeError(w http.ResponseWriter, r *http.Request, status int, definition coreerrors.Definition) {
	controllerhelpers.WriteError(w, r, status, definition)
}

func (c *Controller) GmailPush(w http.ResponseWriter, r *http.Request) {
	if !c.pushEnabled {
		writeError(w, r, http.StatusServiceUnavailable, integrationerrors.NotReady)
		return
	}
	if err := c.verifier.Verify(r.Context(), r.Header.Get(integrationconstants.AuthorizationHeader)); err != nil {
		writeError(w, r, http.StatusUnauthorized, integrationerrors.Forbidden)
		return
	}
	data, err := gmail.DecodePush(r.Body)
	if err != nil {
		writeError(w, r, http.StatusBadRequest, integrationerrors.Invalid)
		return
	}
	ctx, err := scope.WithVerifiedExecution(r.Context(), scope.Execution{
		Target:        scope.Target{Level: scope.Platform},
		Capability:    eventconstants.GmailPushCapability,
		PrincipalType: scope.System,
		PrincipalID:   eventconstants.GmailPushPrincipal,
	})
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, integrationerrors.Forbidden)
		return
	}
	if err = c.service.ProcessPush(ctx, data); err != nil {
		// Pub/Sub retries on publish failure; Communication will ingest later.
		writeError(w, r, http.StatusServiceUnavailable, integrationerrors.Failed)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
