package impl

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	eventconstants "grovehub/services/integration/internal/app/constants/authorization"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	controllerhelpers "grovehub/services/integration/internal/app/controller/helpers"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	webhookconstants "grovehub/services/integration/internal/app/controller/webhook/restricted/constants"
	integrationservices "grovehub/services/integration/internal/app/services/connection"
)

type Controller struct {
	service     integrationservices.ConnectionService
	verifier    webhookrestricted.PushVerifier
	pushEnabled bool
	decodePush  mailcapability.PushDecoder
}

var _ webhookrestricted.WebhookController = (*Controller)(nil)

func New(service integrationservices.ConnectionService, verifier webhookrestricted.PushVerifier, decoder mailcapability.PushDecoder, enabled bool) webhookrestricted.WebhookController {
	return &Controller{
		service:     service,
		verifier:    verifier,
		pushEnabled: enabled,
		decodePush:  decoder,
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
	if c.verifier == nil || c.verifier.Verify(r.Context(), r.Header.Get(integrationconstants.AuthorizationHeader)) != nil {
		writeError(w, r, http.StatusUnauthorized, integrationerrors.Forbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, webhookconstants.MaxBodyBytes)
	data, err := c.decodePush(r.Body)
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
